package bake

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/lahickey/quire/bundle"
)

// cacheDir is where a bake keeps everything it has made, across bakes, under the names a bundle gives them.
type cacheDir string

func (d cacheDir) path(name string) string { return filepath.Join(string(d), name) }

func (d cacheDir) link(out cacheDir, name string) error {
	if os.Link(d.path(name), out.path(name)) == nil {
		return nil
	}
	body, err := d.read(name)
	if err != nil {
		return fmt.Errorf("quire: %s: %w", name, err)
	}
	return out.write(name, body)
}

func (d cacheDir) read(name string) ([]byte, error) { return os.ReadFile(d.path(name)) }

func (d cacheDir) write(name string, body []byte) error {
	f, err := os.CreateTemp(string(d), "."+name+".*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmp)
		}
	}()
	if _, err := f.Write(body); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, d.path(name)); err != nil {
		return err
	}
	ok = true
	return nil
}

func (d cacheDir) size(name string) (int64, bool) {
	st, err := os.Stat(d.path(name))
	if err != nil || st.IsDir() {
		return 0, false
	}
	return st.Size(), true
}

func (d cacheDir) records() map[string]bundle.Record {
	recs, err := bundle.ReadJournal(os.DirFS(string(d)))
	if err != nil {
		return map[string]bundle.Record{}
	}
	return recs
}

func (d cacheDir) copyOut(dest string, records []bundle.Record) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dest), "."+filepath.Base(dest)+".*")
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			_ = os.RemoveAll(tmp)
		}
	}()
	// MkdirTemp is 0700, and this directory becomes dest.
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	out := cacheDir(tmp)
	for _, r := range records {
		for _, v := range r.Files {
			if err := d.link(out, v.Name); err != nil {
				return err
			}
		}
	}
	if err := out.write(bundle.JournalFile, bundle.EncodeJournal(records)); err != nil {
		return err
	}
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return err
	}
	ok = true
	return nil
}
