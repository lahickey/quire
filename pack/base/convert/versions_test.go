package convert

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/lahickey/quire/bake"
)

// version is what a converter's cache keys hold besides its input, and hashes of its inputs in testdata and of what it makes of them.
type version struct {
	Version int
	ID      string
	Inputs  string
	Output  string
}

var (
	versions = map[string]version{
		"card":     {2, "", "5e96e253da695ee6", "4c27a75b23bd651d"},
		"markdown": {10, "", "86510c77de11087d", "8ac35321d2d84209"},
		"mermaid":  {2, "", "05cfe94be601b21b", "b0e9943ea6cd5d9a"},
		"picture":  {1, "webp|78|false|gen2brain/webp@v0.6.4 m=4", "f84b0dd5ed8fde3b", "42d2463c6d779779"},
	}

	patterns = map[string]string{"markdown": "*.md", "mermaid": "*.mmd", "card": "*.json", "picture": "*"}
)

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func inputs(t *testing.T, name string) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("testdata", name, patterns[name]))
	if err != nil || len(files) == 0 {
		t.Fatalf("no inputs for %s in testdata", name)
	}
	return files
}

func add(h hash.Hash, label string, body []byte) {
	_, _ = fmt.Fprintf(h, "%s\x00%d\x00", label, len(body))
	h.Write(body)
}

func sum(h hash.Hash) string { return hex.EncodeToString(h.Sum(nil)[:8]) }

func made(t *testing.T) map[string]version {
	tools := Standard()
	args := map[string][]string{"mermaid": {string(read(t, "testdata/mermaid/fonts.json"))}}
	out := map[string]version{}
	for _, c := range append(slices.Collect(maps.Values(tools.Documents)), tools.Converters...) {
		in, h := sha256.New(), sha256.New()
		add(in, "args", []byte(strings.Join(args[c.Name()], "\x00")))
		for _, f := range inputs(t, c.Name()) {
			body := read(t, f)
			add(in, f, body)
			id := sha256.Sum256(body)
			o, err := c.Convert(bake.Input{Name: "posts/" + filepath.Base(f), ID: hex.EncodeToString(id[:]), Body: body, Args: args[c.Name()]})
			if err != nil {
				t.Fatalf("%s: %v", f, err)
			}
			add(h, f+" "+o.Ext+" "+o.Type, o.Body)
		}
		out[c.Name()] = version{c.Version(), "", sum(in), sum(h)}
	}
	codec, in, h := tools.Pictures, sha256.New(), sha256.New()
	for _, f := range inputs(t, "picture") {
		body := read(t, f)
		add(in, f, body)
		m, err := codec.Open(f, body)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		info := m.Info()
		add(h, fmt.Sprintf("%s %+v", f, info), nil)
		for _, w := range []int{64, 232, info.W} {
			b, err := m.Rung(w)
			if err != nil {
				t.Fatalf("%s at %d: %v", f, w, err)
			}
			add(h, fmt.Sprint(w), b)
		}
	}
	out["picture"] = version{codec.Version(), codec.ID(), sum(in), sum(h)}
	return out
}

// A converter's version is in the key of everything it makes, so what it makes of the same input changes only with it.
func TestOutputsChangeOnlyWithTheirVersion(t *testing.T) {
	got := made(t)
	names := slices.Sorted(maps.Keys(got))
	var bump []string
	for _, name := range names {
		g, w := got[name], versions[name]
		if g.Output != w.Output && g.Version == w.Version && g.ID == w.ID && g.Inputs == w.Inputs {
			bump = append(bump, name)
		}
	}
	if len(bump) > 0 {
		t.Fatalf("what %s makes has changed: bump its Version, then run this again for the table", strings.Join(bump, ", "))
	}
	if !maps.Equal(got, versions) {
		var table strings.Builder
		for _, name := range names {
			g := got[name]
			fmt.Fprintf(&table, "\t%q: {%d, %q, %q, %q},\n", name, g.Version, g.ID, g.Inputs, g.Output)
		}
		t.Fatalf("record in versions:\n\n%s", table.String())
	}
}
