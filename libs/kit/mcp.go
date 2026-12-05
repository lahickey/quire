package kit

import (
	"bufio"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"reflect"
	"slices"
	"strings"

	"github.com/alecthomas/kong"
)

// mcpVersions is the versions of the protocol MCP speaks, newest first: a
// client that asks for another is answered with the newest.
var mcpVersions = []string{"2025-11-25", "2025-06-18", "2025-03-26", "2024-11-05"}

// MCP serves the tool's commands to an MCP client over stdin and stdout, a
// tool for each command that has a --json flag and is not tagged mcp:"-",
// named for its path with _ between the words, as task_add. Each call runs
// the tool itself with what the call gave, so a command behaves as it does
// from a shell, bar that it has no stdin:
// MCP kit.MCP `cmd:"" name:"mcp"`.
type MCP struct{}

// Tool is something an MCP client may call: its name, what it is for, the
// arguments it takes, and what calling it with them does, which is what it
// answers or what was wrong.
type Tool struct {
	Name        string                                    `json:"name"`
	Description string                                    `json:"description"`
	InputSchema Schema                                    `json:"inputSchema"`
	Call        func(args map[string]any) (string, error) `json:"-"`
}

// tool is a command as a Tool: the command, and the words that name it on
// the command line.
type tool struct {
	Tool
	node, top *kong.Node
	path      []string
}

// Schema is the JSON Schema of a tool's arguments, or of one of them.
type Schema struct {
	Type        string            `json:"type"`
	Description string            `json:"description,omitempty"`
	Enum        []string          `json:"enum,omitempty"`
	Items       *Schema           `json:"items,omitempty"`
	Properties  map[string]Schema `json:"properties,omitempty"`
	Required    []string          `json:"required,omitempty"`
}

type request struct {
	ID     jsontext.Value `json:"id,omitempty"`
	Method string         `json:"method"`
	Params struct {
		ProtocolVersion string         `json:"protocolVersion"`
		Name            string         `json:"name"`
		Arguments       map[string]any `json:"arguments"`
	} `json:"params"`
}

// values is the flags a call may set and the positional arguments it gives,
// in order: the flags of the command and of those above it as far as top,
// bar the ones that are the tool's own business and the hidden.
func values(node, top *kong.Node) (flags, positional []*kong.Value) {
	for n := node; n != nil; n = n.Parent {
		for _, f := range n.Flags {
			if !f.Hidden && !slices.Contains([]string{"help", "json", "version"}, f.Name) {
				flags = append(flags, f.Value)
			}
		}
		if n == top {
			break
		}
	}
	return flags, node.Positional
}

func schemaOf(v *kong.Value) Schema {
	s := Schema{Type: "string", Description: v.Help}
	if v.Enum != "" {
		s.Enum = v.EnumSlice()
	}
	switch {
	case v.IsBool():
		s.Type = "boolean"
	case v.IsSlice():
		s.Type, s.Items, s.Enum = "array", &Schema{Type: "string", Enum: s.Enum}, nil
	case v.IsMap():
		s.Type = "object"
	case v.Target.CanInt() || v.Target.CanUint():
		s.Type = "integer"
	case v.Target.Kind() == reflect.Float32 || v.Target.Kind() == reflect.Float64:
		s.Type = "number"
	}
	return s
}

// tools is a tool for each command below node that answers in JSON, named
// for its path from node; path is the words that name node itself.
func tools(top, node *kong.Node, path []string, name ...string) []tool {
	var out []tool
	for _, n := range node.Children {
		if n.Hidden {
			continue
		}
		at, called := append(slices.Clone(path), n.Name), append(slices.Clone(name), n.Name)
		if len(n.Children) > 0 {
			out = append(out, tools(top, n, at, called...)...)
			continue
		}
		if flagNamed(n, "--json") == nil || n.Tag.Get("mcp") == "-" {
			continue
		}
		t := tool{Tool: Tool{Name: strings.Join(called, "_"), Description: n.Help, InputSchema: Schema{Type: "object", Properties: map[string]Schema{}}}, node: n, top: top, path: at}
		flags, positional := values(n, top)
		for _, v := range append(flags, positional...) {
			t.InputSchema.Properties[v.Name] = schemaOf(v)
			if v.Required {
				t.InputSchema.Required = append(t.InputSchema.Required, v.Name)
			}
		}
		out = append(out, t)
	}
	return out
}

// words is a call's value for an argument as the command line has it: one
// word, one for each of a list, or name=value for each of a map.
func words(v any) []string {
	switch v := v.(type) {
	case []any:
		var out []string
		for _, e := range v {
			out = append(out, fmt.Sprint(e))
		}
		return out
	case map[string]any:
		var out []string
		for _, k := range slices.Sorted(maps.Keys(v)) {
			out = append(out, fmt.Sprintf("%s=%v", k, v[k]))
		}
		return out
	}
	return []string{fmt.Sprint(v)}
}

// argv is the command line that runs t with what a call gave: its flags,
// then --, so nothing given as an argument is read as a flag.
func (t tool) argv(args map[string]any) ([]string, error) {
	out := append(slices.Clone(t.path), "--json")
	flags, positional := values(t.node, t.top)
	known := map[string]bool{}
	for _, f := range flags {
		known[f.Name] = true
		v, ok := args[f.Name]
		switch {
		case !ok:
		case f.IsBool():
			if v == true {
				out = append(out, "--"+f.Name)
			}
		default:
			for _, w := range words(v) {
				out = append(out, "--"+f.Name+"="+w)
			}
		}
	}
	out = append(out, "--")
	for _, p := range positional {
		known[p.Name] = true
		if v, ok := args[p.Name]; ok {
			out = append(out, words(v)...)
		}
	}
	for name := range args {
		if !known[name] {
			return nil, fmt.Errorf("%s takes no %s", t.Name, name)
		}
	}
	return out, nil
}

// call runs the tool with what a call gave and is what it printed, or what
// it said went wrong.
func (t tool) call(args map[string]any) (string, error) {
	argv, err := t.argv(args)
	if err != nil {
		return "", err
	}
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	out, err := exec.Command(self, argv...).Output()
	if e, ok := errors.AsType[*exec.ExitError](err); ok {
		return "", errors.New(strings.TrimSpace(string(e.Stderr)))
	}
	return string(out), err
}

func (MCP) Run(ctx *kong.Context) error { return Serve(ctx, ctx.Model.Node) }

// Serve serves the commands below node as MCP does the whole tool's, each
// named for its path from node: for a tool that offers only some of its
// commands.
func Serve(ctx *kong.Context, node *kong.Node) error {
	var path []string
	for n := node; n.Parent != nil; n = n.Parent {
		path = append([]string{n.Name}, path...)
	}
	var all []Tool
	for _, t := range tools(node, node, path) {
		t.Call = t.call
		all = append(all, t.Tool)
	}
	return ServeTools(os.Stdin, os.Stdout, ctx.Model.Name, all)
}

// ServeTools serves tools to the MCP client that writes to in and reads
// out, as the server called name, until in ends.
func ServeTools(in io.Reader, out io.Writer, name string, all []Tool) error {
	lines := bufio.NewReaderSize(in, 1<<20)
	for {
		line, err := lines.ReadBytes('\n')
		if len(line) == 0 && err != nil {
			return nil
		}
		var r request
		if json.Unmarshal(line, &r) != nil || len(r.ID) == 0 {
			continue
		}
		var result, fault any
		switch r.Method {
		case "initialize":
			version := mcpVersions[0]
			if slices.Contains(mcpVersions, r.Params.ProtocolVersion) {
				version = r.Params.ProtocolVersion
			}
			result = map[string]any{
				"protocolVersion": version,
				"capabilities":    map[string]any{"tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": name, "version": Version(name)},
			}
		case "ping":
			result = map[string]any{}
		case "tools/list":
			result = map[string]any{"tools": all}
		case "tools/call":
			i := slices.IndexFunc(all, func(t Tool) bool { return t.Name == r.Params.Name })
			if i < 0 {
				fault = map[string]any{"code": -32602, "message": "no tool " + r.Params.Name}
				break
			}
			text, err := all[i].Call(r.Params.Arguments)
			if err != nil {
				text = err.Error()
			}
			result = map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}, "isError": err != nil}
		default:
			fault = map[string]any{"code": -32601, "message": "no method " + r.Method}
		}
		reply := map[string]any{"jsonrpc": "2.0", "id": r.ID}
		if fault != nil {
			reply["error"] = fault
		} else {
			reply["result"] = result
		}
		b, err := json.Marshal(reply)
		if err != nil {
			return err
		}
		if _, err := out.Write(append(b, '\n')); err != nil {
			return err
		}
	}
}
