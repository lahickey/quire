package bake

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
)

// mounted is a content folder with other folders put within it, each at a path, as if their files were there.
type mounted struct {
	root   fs.FS
	mounts map[string]fs.FS
}

// named is a mounted folder, or one on the way to it, as it is listed in the folder that holds it.
type named struct {
	fs.DirEntry
	name string
}

func (n named) Name() string { return n.name }

func mount(root fs.FS, mounts map[string]string) (fs.FS, error) {
	if root == nil {
		return nil, errors.New("quire: mounts need a content folder to mount into")
	}
	m := mounted{root: root, mounts: map[string]fs.FS{}}
	for at, dir := range mounts {
		if !fs.ValidPath(at) || at == "." {
			return nil, fmt.Errorf("quire: mount %q: not a path within the content", at)
		}
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			return nil, fmt.Errorf("quire: mount %q: %s is not a folder", at, dir)
		}
		m.mounts[at] = os.DirFS(dir)
	}
	return m, nil
}

func (m mounted) find(name string) (fs.FS, string) {
	for at, f := range m.mounts {
		if name == at {
			return f, "."
		}
		if rest, ok := strings.CutPrefix(name, at+"/"); ok {
			return f, rest
		}
	}
	return m.root, name
}

func (m mounted) Open(name string) (fs.File, error) {
	f, rest := m.find(name)
	return f.Open(rest)
}

// ReadDir lists a folder, with the folders mounted in it, or beneath it, among what it holds.
func (m mounted) ReadDir(name string) ([]fs.DirEntry, error) {
	f, rest := m.find(name)
	entries, err := fs.ReadDir(f, rest)
	if f != m.root {
		return entries, err
	}
	prefix := name + "/"
	if name == "." {
		prefix = ""
	}
	found := false
	for at, mf := range m.mounts {
		rest, ok := strings.CutPrefix(at, prefix)
		if !ok {
			continue
		}
		first, _, _ := strings.Cut(rest, "/")
		info, err := fs.Stat(mf, ".")
		if err != nil {
			return nil, err
		}
		entries = slices.DeleteFunc(entries, func(e fs.DirEntry) bool { return e.Name() == first })
		entries = append(entries, named{fs.FileInfoToDirEntry(info), first})
		found = true
	}
	if err != nil && (!found || !errors.Is(err, fs.ErrNotExist)) {
		return nil, err
	}
	slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return entries, nil
}
