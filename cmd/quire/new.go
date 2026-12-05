package main

import (
	"bytes"
	"cmp"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"

	"github.com/lahickey/quire/examples"
)

const (
	quirePath = "github.com/lahickey/quire"
	scaffold  = "scaffold"
)

func starters() []string {
	entries, _ := fs.ReadDir(examples.Files, ".")
	var out []string
	for _, e := range entries {
		if e.IsDir() && e.Name() != scaffold {
			out = append(out, e.Name())
		}
	}
	return out
}

func starter(name string) string {
	for _, s := range starters() {
		if _, short, _ := strings.Cut(s, "-"); name == s || name == short {
			return s
		}
	}
	log.Fatalf("quire: no example %q; there is %s", name, strings.Join(starters(), ", "))
	return ""
}

func moduleVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok || !strings.HasPrefix(bi.Main.Version, "v") || strings.Contains(bi.Main.Version, "+dirty") {
		return "latest"
	}
	return bi.Main.Version
}

func goTool(dir string, args ...string) {
	cmd := exec.Command("go", args...)
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("go %s: %v", strings.Join(args, " "), err)
	}
}

func copyInto(dir, from string) {
	sub, err := fs.Sub(examples.Files, from)
	if err == nil {
		err = os.CopyFS(dir, sub)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func rename(dir, from, to string) error {
	return filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || (filepath.Ext(p) != ".go" && filepath.Ext(p) != ".templ") {
			return err
		}
		body, err := os.ReadFile(p)
		if err != nil || !bytes.Contains(body, []byte(from)) {
			return err
		}
		return os.WriteFile(p, bytes.ReplaceAll(body, []byte(from), []byte(to)), 0o644)
	})
}

func (c *newCmd) Run() error {
	dir, err := filepath.Abs(c.Dir)
	if err != nil {
		return err
	}
	from := starter(c.From)
	if entries, _ := os.ReadDir(dir); len(entries) > 0 {
		log.Fatalf("quire: %s is not empty", dir)
	}

	copyInto(dir, from)
	copyInto(dir, scaffold)
	if c.NoJust {
		_ = os.Remove(filepath.Join(dir, "justfile"))
	}
	mod := cmp.Or(c.Module, filepath.Base(dir))
	if err := rename(dir, quirePath+"/examples/"+from, mod); err != nil {
		return err
	}

	goTool(dir, "mod", "init", mod)
	if c.Replace != "" {
		goTool(dir, "mod", "edit", "-require", quirePath+"@v0.0.0", "-replace", quirePath+"="+c.Replace)
	} else {
		goTool(dir, "get", quirePath+"@"+moduleVersion())
	}
	goTool(dir, "mod", "edit", "-tool", "github.com/a-h/templ/cmd/templ")
	goTool(dir, "mod", "tidy")
	fmt.Printf("%s is a copy of %s. In it, `go run .` serves the site on :8090.\n", c.Dir, from)
	return nil
}
