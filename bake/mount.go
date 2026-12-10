package bake

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
)

// mounted is a content folder with other folders put within it, each at a path, as if their files were there.
type mounted struct {
	root   fs.FS
	mounts map[string]fs.FS
}

// named is a mounted folder, or one on the way to it, under the name it has where it is put.
type named struct {
	fs.FileInfo
	name string
}

// dir is an open folder that lists what is mounted in it with what it holds.
type dir struct {
	fs.File
	m       mounted
	name    string
	info    fs.FileInfo
	entries []fs.DirEntry
	listed  bool
}

func (n named) Name() string { return n.name }

func (d *dir) Stat() (fs.FileInfo, error) { return d.info, nil }

func (d *dir) ReadDir(n int) ([]fs.DirEntry, error) {
	if !d.listed {
		entries, err := d.m.ReadDir(d.name)
		if err != nil {
			return nil, err
		}
		d.entries, d.listed = entries, true
	}
	if n <= 0 {
		n = len(d.entries)
	} else if len(d.entries) == 0 {
		return nil, io.EOF
	}
	n = min(n, len(d.entries))
	out := d.entries[:n]
	d.entries = d.entries[n:]
	return out, nil
}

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

func (m mounted) find(name string) (f fs.FS, rest string, inMount bool) {
	for at, f := range m.mounts {
		if name == at {
			return f, ".", true
		}
		if rest, ok := strings.CutPrefix(name, at+"/"); ok {
			return f, rest, true
		}
	}
	return m.root, name, false
}

// within is the first part of each mount's path beneath a folder, in order, each once.
func (m mounted) within(name string) []string {
	prefix := name + "/"
	if name == "." {
		prefix = ""
	}
	var out []string
	for _, at := range slices.Sorted(maps.Keys(m.mounts)) {
		if rest, ok := strings.CutPrefix(at, prefix); ok {
			first, _, _ := strings.Cut(rest, "/")
			out = append(out, first)
		}
	}
	return slices.Compact(out)
}

// Open opens a file, or a folder: one mounted, one of the content's, or one that is only the way to a mount.
func (m mounted) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	f, rest, inMount := m.find(name)
	file, err := f.Open(rest)
	if within := m.within(name); errors.Is(err, fs.ErrNotExist) && !inMount && len(within) > 0 {
		file, err := m.Open(path.Join(name, within[0]))
		if d, ok := file.(*dir); ok {
			d.name, d.info = name, named{d.info, path.Base(name)}
		}
		return file, err
	}
	if err != nil {
		return nil, err
	}
	info, err := file.Stat()
	if err != nil {
		return nil, errors.Join(err, file.Close())
	}
	if !info.IsDir() {
		return file, nil
	}
	return &dir{File: file, m: m, name: name, info: named{info, path.Base(name)}}, nil
}

// ReadDir lists a folder, with the folders mounted in it, or beneath it, among what it holds.
func (m mounted) ReadDir(name string) ([]fs.DirEntry, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrInvalid}
	}
	f, rest, inMount := m.find(name)
	entries, err := fs.ReadDir(f, rest)
	if inMount {
		return entries, err
	}
	within := m.within(name)
	if err != nil && (len(within) == 0 || !errors.Is(err, fs.ErrNotExist)) {
		return nil, err
	}
	for _, first := range within {
		info, err := fs.Stat(m, path.Join(name, first))
		if err != nil {
			return nil, err
		}
		entries = slices.DeleteFunc(entries, func(e fs.DirEntry) bool { return e.Name() == first })
		entries = append(entries, fs.FileInfoToDirEntry(info))
	}
	slices.SortFunc(entries, func(a, b fs.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return entries, nil
}
