package model

import (
	"cmp"
	"encoding/json/v2"
	"fmt"
	"log/slog"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	QuireDir = ".quire"
	slotMark = "\x00"
)

// BakeSpec is where a bake reads, where it writes, and where it reports what it made.
type BakeSpec struct {
	Content string
	// Mounts puts other folders within the content, each at a path in it, as if their files were there.
	Mounts map[string]string
	Dir    string
	// Local is a bake for the binary that made it, which serves it at once: its bundle is run/, apart from the bundle a build ships.
	Local bool
	Log   *slog.Logger
}

// PictureSlot is a picture or a video beside the text. Figure says it stood in a paragraph of its own.
type PictureSlot struct {
	Name    string `json:"name"`
	Alt     string `json:"alt,omitempty"`
	Caption string `json:"caption,omitempty"`
	Figure  bool   `json:"figure,omitzero"`
}

// FenceSlot is a named fence. HTML is the code block it is when nothing claims it.
// One with a Body as well may be drawn by a widget of its name; one without is in a language the bake highlighted, and is final.
type FenceSlot struct {
	Name string `json:"name"`
	Info string `json:"info,omitempty"`
	Body string `json:"body,omitempty"`
	HTML string `json:"html,omitempty"`
}

// Slot is a place in a baked document that something goes: a picture, or a fence.
type Slot struct {
	Picture PictureSlot `json:"picture,omitzero"`
	Fence   FenceSlot   `json:"fence,omitzero"`
}

// BakedDocument is a document as a converter leaves it: its raw frontmatter, and HTML with a mark where each slot goes.
type BakedDocument struct {
	Path     string    `json:"path"`
	Front    string    `json:"front"`
	HTML     string    `json:"html"`
	Words    int       `json:"words,omitzero"`
	Headings []Heading `json:"headings,omitempty"`
	Slots    []Slot    `json:"slots,omitempty"`
}

func (s BakeSpec) WithDefaults() BakeSpec {
	s.Content = cmp.Or(s.Content, "content")
	s.Dir = cmp.Or(s.Dir, QuireDir)
	s.Log = cmp.Or(s.Log, slog.Default())
	return s
}

func (s BakeSpec) Bundle() string {
	if s.Local {
		return filepath.Join(s.Dir, "run")
	}
	return filepath.Join(s.Dir, "bundle")
}

func (s BakeSpec) Cache() string { return filepath.Join(s.Dir, "cache") }

func Resolve(doc, ref string) string {
	if rest, ok := strings.CutPrefix(ref, "/"); ok {
		return path.Clean(rest)
	}
	return path.Join(path.Dir(doc), ref)
}

// SlotMark is what a converter writes in the HTML where slot i goes.
func SlotMark(i int) string { return slotMark + strconv.Itoa(i) + slotMark }

func (d BakedDocument) Fill(fill func(Slot) (string, error)) (string, error) {
	var b strings.Builder
	rest := d.HTML
	for {
		before, after, ok := strings.Cut(rest, slotMark)
		b.WriteString(before)
		if !ok {
			return b.String(), nil
		}
		n, tail, _ := strings.Cut(after, slotMark)
		i, err := strconv.Atoi(n)
		if err != nil || i < 0 || i >= len(d.Slots) {
			return "", fmt.Errorf("%s: the bundle names slot %q, which it does not hold; rebake", d.Path, n)
		}
		html, err := fill(d.Slots[i])
		if err != nil {
			return "", fmt.Errorf("%s: %w", d.Path, err)
		}
		b.WriteString(html)
		rest = tail
	}
}

func (d BakedDocument) Encode() ([]byte, error) { return json.Marshal(d) }

func DecodeBaked(body []byte) (BakedDocument, error) {
	var d BakedDocument
	err := json.Unmarshal(body, &d)
	return d, err
}
