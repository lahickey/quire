package quire

import (
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/lahickey/quire/model"
	"github.com/lahickey/quire/site"
)

const q = "github.com/lahickey/quire"

func TestServingLinksNoBake(t *testing.T) {
	heavy := []string{q + "/bake", q + "/pack/base/convert", "github.com/yuin/goldmark", q + "/libs/lexis"}
	for what, args := range map[string][]string{
		"the serving parts":             {"./site", "./server", "./libs/streams", "./feature/..."},
		"quire built with quire_nobake": {"-tags", "quire_nobake", "."},
	} {
		out, err := exec.Command("go", append([]string{"list", "-deps"}, args...)...).Output()
		if err != nil {
			t.Fatal(err)
		}
		for _, dep := range strings.Fields(string(out)) {
			if slices.ContainsFunc(heavy, func(pkg string) bool { return strings.HasPrefix(dep, pkg) }) {
				t.Errorf("%s links %s", what, dep)
			}
		}
	}
}

// The tree, lowest first: a package imports nothing above its own tier.
func tier(pkg string) int {
	for i, prefixes := range [][]string{
		{"/model", "/service/"},
		{"/bundle"},
		{"/site"},
		{"/pack/", "/feature/"},
		{"/server"},
		{""},
	} {
		for _, p := range prefixes {
			if pkg == q+p || p != "" && strings.HasPrefix(pkg, q+p) && (strings.HasSuffix(p, "/") || strings.HasPrefix(pkg, q+p+"/")) {
				return i
			}
		}
	}
	return -1
}

func TestLayers(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", "{{.ImportPath}} {{join .Imports \" \"}}", "./...").Output()
	if err != nil {
		t.Fatal(err)
	}
	none := func(string) bool { return false }
	may := map[string]func(string) bool{
		q + "/model":         func(p string) bool { return p == q+"/model/palette" },
		q + "/model/palette": none,
		q + "/model/fonts":   none,
		q + "/bundle":        func(p string) bool { return p == q+"/model" },
		q + "/pack/base/ui":  func(p string) bool { return p == q+"/model" || p == q+"/model/palette" },
	}
	for line := range strings.Lines(string(out)) {
		f := strings.Fields(line)
		pkg := f[0]
		for _, imp := range f[1:] {
			if !strings.HasPrefix(imp, q) {
				continue
			}
			if from, to := tier(pkg), tier(imp); from >= 0 && to > from {
				t.Errorf("%s imports %s, which is above it", pkg, imp)
			}
			if (strings.HasPrefix(pkg, q+"/pack/") || strings.HasPrefix(pkg, q+"/feature/") || strings.HasPrefix(pkg, q+"/service/")) && strings.HasPrefix(imp, q+"/internal/") {
				t.Errorf("%s imports %s, which one from outside could not", pkg, imp)
			}
			if strings.HasPrefix(pkg, q+"/libs/") && !strings.HasPrefix(imp, q+"/libs/") {
				t.Errorf("%s imports %s", pkg, imp)
			}
			if rule, ok := may[pkg]; ok && !rule(imp) {
				t.Errorf("%s imports %s", pkg, imp)
			}
		}
	}
}

func TestShipEmbedsEveryBundle(t *testing.T) {
	t.Chdir(t.TempDir())
	d := site.Describe(model.Identity{}, site.FeatureFunc(func(*site.Site) error { return nil }))
	dirs := []string{"", ".quire/shop"}
	for _, dir := range dirs {
		if err := Bake(d, model.BakeSpec{Dir: dir}); err != nil {
			t.Fatal(err)
		}
	}
	ship, err := os.ReadFile(".quire/ship.go")
	if err != nil || !strings.Contains(string(ship), "//go:embed all:.quire/bundle all:.quire/shop/bundle\n") {
		t.Fatalf("ship.go does not embed both bundles: %v\n%s", err, ship)
	}
	for _, dir := range dirs {
		if _, err := Bundle(model.BakeSpec{Dir: dir}); err != nil {
			t.Errorf("the bundle baked into %q does not open: %v", dir, err)
		}
	}
	shipped, _ := os.Stat(".quire/bundle")
	if err := Bake(d, model.BakeSpec{Local: true}); err != nil {
		t.Fatal(err)
	}
	if again, err := os.ReadFile(".quire/ship.go"); err != nil || string(again) != string(ship) {
		t.Errorf("a local bake rewrote ship.go: %v\n%s", err, again)
	}
	if now, err := os.Stat(".quire/bundle"); err != nil || !os.SameFile(now, shipped) {
		t.Errorf("a local bake replaced the bundle a build ships: %v", err)
	}
	if _, err := Bundle(model.BakeSpec{Local: true}); err != nil {
		t.Errorf("the local bundle does not open: %v", err)
	}
}

func TestSheetsSetTypeOnlyThroughRoles(t *testing.T) {
	decl := regexp.MustCompile(`(?m)^\s*(font|font-size|letter-spacing|text-transform|line-height)\s*:\s*([^;]*);`)
	for _, root := range []string{"pack", "examples", "www"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || filepath.Ext(path) != ".css" || d.Name() == "type.css" {
				return err
			}
			body, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range decl.FindAllStringSubmatch(string(body), -1) {
				if m[1] == "line-height" && (m[2] == "0" || m[2] == "1") {
					continue
				}
				t.Errorf("%s sets %s; type comes from a role in type.css", path, m[1])
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
