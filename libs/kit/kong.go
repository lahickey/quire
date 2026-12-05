// Package kit holds what the command lines of Quire, archr and assay share.
package kit

import (
	"fmt"
	"os"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/alecthomas/kong"
)

// Completers fill a value whose field is tagged complete:"<name>", from the
// values its command was given before it. Bind one with kong.Bind.
type Completers map[string]func(given []string) []string

// Completion prints fish's tab completion for the tool.
type Completion struct{}

// Complete is the command Completion's script runs, hidden:
// Complete kit.Complete `cmd:"" name:"__complete" hidden:""`.
type Complete struct {
	Words []string `arg:"" optional:"" passthrough:""`
}

// fishScript has fish ask the tool what may follow what is typed; :files
// hands it back to fish's own completion of paths.
const fishScript = `function __%[1]s_complete
    set -l got (%[1]s __complete -- (commandline -xpc)[2..] (commandline -ct))
    if test "$got" = :files
        __fish_complete_path (commandline -ct)
    else
        string join \n -- $got
    end
end
complete -c %[1]s -f -a '(__%[1]s_complete)'
`

// Described is a completion's word with what it is, after a tab.
func Described(word, what string) string {
	if what == "" {
		return word
	}
	return word + "\t" + what
}

// summary is help's first clause, which is what a completion has room for.
func summary(help string) string {
	help, _, _ = strings.Cut(help, ": ")
	help, _, _ = strings.Cut(help, ". ")
	return strings.TrimSuffix(help, ".")
}

// withArgs is the command that takes node's flags and arguments when none is
// named.
func withArgs(node *kong.Node) *kong.Node {
	if d := node.DefaultCmd; d != nil && d.Tag.Default == "withargs" {
		return d
	}
	return nil
}

func flagNamed(node *kong.Node, word string) *kong.Flag {
	if node == nil {
		return nil
	}
	name, _, _ := strings.Cut(word, "=")
	for _, group := range node.AllFlags(false) {
		for _, f := range group {
			if name == "--"+f.Name || (f.Short != 0 && name == "-"+string(f.Short)) || slices.Contains(f.Aliases, strings.TrimPrefix(name, "--")) {
				return f
			}
		}
	}
	return nil
}

func valuesOf(v *kong.Value, given []string, fill Completers) []string {
	if f := fill[v.Tag.Get("complete")]; f != nil {
		return f(given)
	}
	if v.Tag.Type == "path" || v.Tag.Type == "existingfile" {
		return []string{":files"}
	}
	return v.EnumSlice()
}

// completions is what may come next on a command line that began at root
// with words, the last of them the one being typed: a word on each line,
// with what it is after a tab.
func completions(root *kong.Node, words []string, fill Completers) []string {
	node, typing := root, ""
	if n := len(words); n > 0 {
		words, typing = words[:n-1], words[n-1]
	}
	var given []string
	var wants *kong.Flag
	for _, w := range words {
		if wants != nil {
			wants = nil
			continue
		}
		f := flagNamed(node, w)
		if f == nil {
			if f = flagNamed(withArgs(node), w); f != nil {
				node = withArgs(node)
			}
		}
		if f != nil {
			if !f.IsBool() && !strings.Contains(w, "=") {
				wants = f
			}
			continue
		}
		if i := slices.IndexFunc(node.Children, func(n *kong.Node) bool { return n.Name == w || slices.Contains(n.Aliases, w) }); i >= 0 && len(given) == 0 {
			node = node.Children[i]
			continue
		}
		if d := withArgs(node); d != nil && len(node.Positional) == 0 {
			node = d
		}
		given = append(given, w)
	}
	if wants != nil {
		return valuesOf(wants.Value, nil, fill)
	}
	args := node
	if d := withArgs(node); d != nil {
		args = d
	}
	var out []string
	if strings.HasPrefix(typing, "-") {
		for _, group := range args.AllFlags(true) {
			for _, f := range group {
				out = append(out, Described("--"+f.Name, summary(f.Help)))
			}
		}
		return out
	}
	if len(given) == 0 {
		for _, n := range node.Children {
			if !n.Hidden {
				out = append(out, Described(n.Name, summary(n.Help)))
			}
		}
	}
	if p := args.Positional; len(p) > 0 {
		if i := min(len(given), len(p)-1); i == len(given) || p[i].IsSlice() {
			out = append(out, valuesOf(p[i], given, fill)...)
		}
	}
	return out
}

// shorten leaves each command below node a line in a list of commands: its
// help's first clause.
func shorten(node *kong.Node) {
	for _, n := range node.Children {
		n.Help = summary(n.Help)
		shorten(n)
	}
}

// Parse reads the command line into grammar, a kong struct, for the tool
// called name, and exits on what it cannot read. Help lists only the
// commands one below where it is asked, a line each under the groups their
// group tags name, and a command's own help has its text in full, its own
// commands under no group but one of their own. fill
// completes values, and ${version} is the tool's.
func Parse(grammar any, name, description string, fill Completers) *kong.Context {
	return kong.Parse(grammar, kong.Name(name), kong.Description(description),
		kong.Vars{"version": Version(name)}, kong.Bind(fill),
		kong.ConfigureHelp(kong.HelpOptions{Compact: true, NoExpandSubcommands: true}),
		kong.Help(func(options kong.HelpOptions, ctx *kong.Context) error {
			at := ctx.Model.Node
			if sel := ctx.Selected(); sel != nil {
				at, sel.Group = sel, nil
			}
			shorten(at)
			return kong.DefaultHelpPrinter(options, ctx)
		}))
}

// Run strips the -- that kong passes through.
func (cmd *Complete) Run(ctx *kong.Context, fill Completers) error {
	words := cmd.Words
	if len(words) > 0 && words[0] == "--" {
		words = words[1:]
	}
	for _, line := range completions(ctx.Model.Node, words, fill) {
		fmt.Println(line)
	}
	return nil
}

func (Completion) Run(ctx *kong.Context) error {
	fmt.Printf(fishScript, ctx.Model.Name)
	return nil
}

// Version is the tool's name, its module's version, and when its binary was
// built, for kong.VersionFlag's ${version}.
func Version(name string) string {
	info, _ := debug.ReadBuildInfo()
	built := ""
	if exe, err := os.Executable(); err == nil {
		if fi, err := os.Stat(exe); err == nil {
			built = fi.ModTime().Format(" (built 2006-01-02 15:04:05)")
		}
	}
	return name + " " + info.Main.Version + built
}
