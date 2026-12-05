package kit

import (
	"strings"
	"testing"

	"github.com/alecthomas/kong"
)

func TestCompletions(t *testing.T) {
	var grammar struct {
		Out  string `short:"o"`
		Open struct {
			Spec []string `arg:"" optional:"" enum:"s,t"`
			Dir  string   `short:"C"`
		} `cmd:"" default:"withargs" hidden:""`
		Run struct {
			Yes   bool     `short:"y"`
			Mode  string   `enum:"a,b" default:"a"`
			Words []string `arg:"" optional:"" enum:"x,y"`
		} `cmd:"" aliases:"r"`
	}
	root := kong.Must(&grammar).Model.Node
	for _, c := range []struct {
		words []string
		want  string
	}{
		{nil, "run s t"},
		{[]string{"-o", "run", ""}, "run s t"},
		{[]string{"--out", "v", "run", "-y", "--mode", ""}, "a b"},
		{[]string{"run", "--mode=a", ""}, "x y"},
		{[]string{"r", "x", "y", ""}, "x y"},
		{[]string{"run", "--m"}, "--help --out --yes --mode"},
		{[]string{"-C", ".", ""}, "s t"},
		{[]string{"s", "-C", ".", ""}, "s t"},
	} {
		var got []string
		for _, line := range completions(root, c.words, nil) {
			word, _, _ := strings.Cut(line, "\t")
			got = append(got, word)
		}
		if strings.Join(got, " ") != c.want {
			t.Errorf("%q: got %q, want %q", c.words, got, c.want)
		}
	}
}

func TestTools(t *testing.T) {
	var grammar struct {
		Dir  string `short:"C"`
		Task struct {
			Add struct {
				Name string   `required:""`
				To   string   `enum:"next,found" default:"found"`
				Yes  bool     `short:"y"`
				Set  []string `placeholder:"K=V"`
				Text []string `arg:""`
				JSON bool     `name:"json"`
			} `cmd:""`
			Open struct{} `cmd:""`
			Feed struct {
				JSON bool `name:"json"`
			} `cmd:"" mcp:"-"`
		} `cmd:""`
	}
	root := kong.Must(&grammar).Model.Node
	all := tools(root, root, nil)
	if len(all) != 1 || all[0].Name != "task_add" {
		t.Fatalf("the tools are %+v", all)
	}
	in := all[0].InputSchema
	if got := strings.Join(in.Required, " "); got != "name text" {
		t.Errorf("required is %q", got)
	}
	if p := in.Properties; p["yes"].Type != "boolean" || p["set"].Type != "array" || strings.Join(p["to"].Enum, " ") != "next found" || p["name"].Enum != nil || p["dir"].Type != "string" {
		t.Errorf("the properties are %+v", p)
	}
	argv, err := all[0].argv(map[string]any{"name": "a", "yes": true, "set": []any{"x=1", "y=2"}, "text": []any{"-m", "two words"}})
	if got, want := strings.Join(argv, "|"), "task|add|--json|--name=a|--yes|--set=x=1|--set=y=2|--|-m|two words"; err != nil || got != want {
		t.Errorf("argv is %q, %v, want %q", got, err, want)
	}
	if _, err := all[0].argv(map[string]any{"nope": 1}); err == nil {
		t.Error("an argument the command does not take was let through")
	}
	below := tools(root.Children[0], root.Children[0], []string{"task"})
	if _, above := below[0].InputSchema.Properties["dir"]; len(below) != 1 || below[0].Name != "add" || above || below[0].path[0] != "task" {
		t.Errorf("the tools below task are %+v", below)
	}
}
