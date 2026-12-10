package bake_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/lahickey/quire/bake"
	"github.com/lahickey/quire/internal/testkit"
	"github.com/lahickey/quire/model"
	"github.com/lahickey/quire/pack/base/convert"
	"github.com/lahickey/quire/pack/base/convert/picture"
)

func photoMasters(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(n)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, n), testkit.Photo(t, 600, 400, false), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func bakeAll(s model.BakeSpec) error {
	b, err := bake.Start(s, convert.Standard())
	if err != nil {
		return err
	}
	err = fs.WalkDir(os.DirFS(s.Content), ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		_, err = b.Picture(name)
		return err
	})
	if err != nil {
		return err
	}
	_, err = b.Finish()
	return err
}

func bakeCounted(t *testing.T, s model.BakeSpec) (enc int64) {
	t.Helper()
	e0 := picture.Encodes()
	if err := bakeAll(s); err != nil {
		t.Fatal(err)
	}
	return picture.Encodes() - e0
}

func TestDirectoriesMustNotOverlap(t *testing.T) {
	src := photoMasters(t, "a.png")
	for what, dir := range map[string]string{
		"dir holds content": filepath.Dir(src),
		"content holds dir": filepath.Join(src, ".quire"),
	} {
		if err := bakeAll(model.BakeSpec{Content: src, Dir: dir}); err == nil {
			t.Errorf("%s: baked without an error", what)
		}
	}
	if _, err := os.Stat(filepath.Join(src, "a.png")); err != nil {
		t.Fatalf("a refused bake touched the content: %v", err)
	}
}

func TestAMissingVariantIsEncodedAgain(t *testing.T) {
	s := model.BakeSpec{Content: photoMasters(t, "a.png"), Dir: t.TempDir()}
	bakeCounted(t, s)
	name := testkit.ReadJournal(t, s.Cache())["a.png"].Files[0].Name
	if err := os.Remove(filepath.Join(s.Cache(), name)); err != nil {
		t.Fatal(err)
	}
	if enc := bakeCounted(t, s); enc != 1 {
		t.Errorf("re-encoded %d variants, want the one that went missing", enc)
	}
	if _, err := os.Stat(filepath.Join(s.Bundle(), name)); err != nil {
		t.Error("the variant is still missing from out")
	}
}

func TestMountsAreFoundAsIfInTheContent(t *testing.T) {
	content, product := t.TempDir(), t.TempDir()
	for _, f := range []string{filepath.Join(content, "products", "a.md"), filepath.Join(product, "index.md"), filepath.Join(product, "docs", "x.md")} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	b, err := bake.Start(model.BakeSpec{Content: content, Dir: t.TempDir(), Mounts: map[string]string{"products/b": product, "away/c": product}})
	if err != nil {
		t.Fatal(err)
	}
	for pattern, want := range map[string]string{
		"products/*.md":        "products/a.md",
		"*/*/index.md":         "away/c/index.md products/b/index.md",
		"products/b/docs/*.md": "products/b/docs/x.md",
	} {
		names, err := b.Names(pattern)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(names, " "); got != want {
			t.Errorf("%s finds %q, want %q", pattern, got, want)
		}
	}
}

func TestMountedContentIsAFileSystem(t *testing.T) {
	content, product := t.TempDir(), t.TempDir()
	for _, f := range []string{filepath.Join(content, "posts", "hello.md"), filepath.Join(product, "logo.png"), filepath.Join(product, "docs", "x.md")} {
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, at := range []string{"img", "posts", "posts/img", "away/img"} {
		fsys, err := bake.Mount(os.DirFS(content), map[string]string{at: product, "away/too": product})
		if err != nil {
			t.Fatal(err)
		}
		if err := fstest.TestFS(fsys, at+"/logo.png", at+"/docs/x.md", "away/too/logo.png"); err != nil {
			t.Errorf("mounted at %s: %v", at, err)
		}
	}
	fsys, err := bake.Mount(fstest.MapFS{"posts/hello.md": {Data: []byte("x")}}, map[string]string{"img": product})
	if err != nil {
		t.Fatal(err)
	}
	if err := fstest.TestFS(fsys, "posts/hello.md", "img/logo.png"); err != nil {
		t.Error(err)
	}
}
