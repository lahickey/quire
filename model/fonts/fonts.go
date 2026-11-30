// Package fonts is a font set: the faces a browser is sent, and how wide each character is for laying text out.
package fonts

import (
	"encoding/json/v2"
	"fmt"
	"io/fs"
)

// File is a font set's description, beside the faces it names.
const File = "fonts.json"

type Face struct {
	File   string `json:"file"`
	Subset string `json:"subset"`
	Weight string `json:"weight"`
	Style  string `json:"style"`
	Range  string `json:"range"`
}

// Widths is how wide each character of one weight is, in units of which Em make the font's size.
// Of holds only the characters that are not Default wide.
type Widths struct {
	Em      int          `json:"em"`
	Default int          `json:"default"`
	Of      map[rune]int `json:"of,omitempty"`
}

type Family struct {
	Name  string `json:"name"`
	Faces []Face `json:"faces"`

	// Widths is by weight, for whatever lays text out where no browser is: quire fonts writes it.
	Widths map[int]Widths `json:"widths"`
}

// Set is the fonts a site draws in: a family for text and one for code, each with the faces a browser is sent
// and how wide its characters are.
type Set struct {
	Text Family `json:"text"`
	Mono Family `json:"mono"`
}

// Width is how wide a string is at a size, in the weight asked for or in 400 if the family has no such weight.
func (f Family) Width(weight int, s string, size float64) float64 {
	w, ok := f.Widths[weight]
	if !ok {
		w = f.Widths[400]
	}
	if w.Em == 0 {
		return 0
	}
	units := 0
	for _, r := range s {
		if a, ok := w.Of[r]; ok {
			units += a
		} else {
			units += w.Default
		}
	}
	return float64(units) * size / float64(w.Em)
}

func Read(fsys fs.FS) (Set, error) {
	var s Set
	b, err := fs.ReadFile(fsys, File)
	if err != nil {
		return s, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("%s: %w", File, err)
	}
	if s.Text.Name == "" || s.Mono.Name == "" {
		return s, fmt.Errorf("%s: needs both families", File)
	}
	return s, nil
}
