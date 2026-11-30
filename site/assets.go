package site

import (
	_ "embed"
	"fmt"
	"io/fs"
	"strings"

	"github.com/lahickey/quire/model"
)

const layerOrder = "@layer base, feature, pack, site;\n"

//go:embed datastar.js
var datastarJS []byte

// asset is one sheet, script or icon: read from fsys by name, or body when it was made and not read.
type asset struct {
	fsys  fs.FS
	name  string
	body  []byte
	layer string
	at    model.Width
}

func (a asset) read() []byte {
	if a.fsys == nil {
		return a.body
	}
	body, err := fs.ReadFile(a.fsys, a.name)
	if err != nil {
		panic("quire: " + a.name + ": " + err.Error())
	}
	return body
}

func media(s model.Scale, w model.Width) string {
	switch w {
	case model.WidthNarrow:
		return fmt.Sprintf("@media (width < %dpx)", s.Measure())
	case model.WidthWide:
		return fmt.Sprintf("@media (width >= %dpx)", s.Wide())
	case model.WidthFull:
		return fmt.Sprintf("@media (width >= %dpx)", s.Full())
	}
	return ""
}

func appendCSS(b *strings.Builder, layer, name, query string, body []byte) {
	if b.Len() == 0 {
		b.WriteString(layerOrder)
	} else {
		b.WriteString("\n")
	}
	fmt.Fprintf(b, "/* --- %s --- */\n", name)
	if query != "" {
		fmt.Fprintf(b, "%s {\n", query)
	}
	fmt.Fprintf(b, "@layer %s {\n", layer)
	b.Write(body)
	if !strings.HasSuffix(string(body), "\n") {
		b.WriteString("\n")
	}
	b.WriteString("}\n")
	if query != "" {
		b.WriteString("}\n")
	}
}

func appendJS(b *strings.Builder, name string, body []byte) {
	if b.Len() > 0 {
		b.WriteString("\n")
	}
	fmt.Fprintf(b, "/* --- %s --- */\n(function () {\n\"use strict\";\n", name)
	b.Write(body)
	if !strings.HasSuffix(string(body), "\n") {
		b.WriteString("\n")
	}
	b.WriteString("})();\n")
}

// stylesheet is one sheet in four layers: the look at the bottom, then named features, packs and the site, each at its width.
func stylesheet(scale model.Scale, fonts []byte, sheets []asset) []byte {
	var b strings.Builder
	if len(fonts) > 0 {
		appendCSS(&b, "base", "fonts", "", fonts)
	}
	for _, w := range append([]model.Width{0}, model.Widths...) {
		q := ""
		if w != 0 {
			q = media(scale, w)
		}
		for _, layer := range []string{"base", "feature", "pack", "site"} {
			for _, a := range sheets {
				if a.at == w && a.layer == layer {
					appendCSS(&b, layer, a.name, q, a.read())
				}
			}
		}
	}
	return []byte(b.String())
}

func script(scripts []asset) []byte {
	var b strings.Builder
	for _, a := range scripts {
		appendJS(&b, a.name, a.read())
	}
	return []byte(b.String())
}
