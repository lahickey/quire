// Package www is Quire's documentation site as it is, for whichever site serves it to place.
package www

import (
	"embed"
	"strings"

	"github.com/lahickey/quire"
	"github.com/lahickey/quire/model"
	"github.com/lahickey/quire/model/palette"
	"github.com/lahickey/quire/pack/docs"
	"github.com/lahickey/quire/site"
)

//go:embed site.css
var css embed.FS

func swatch(_, body string) (string, error) {
	return `<p class="swatch">` + strings.TrimSpace(body) + `</p>`, nil
}

func declare(s *site.Site) error {
	s.SetWidget("swatch", swatch)
	s.AddRedirect("/docs/redirects", "/docs/content")
	s.AddStylesheets(css, "site.css")
	return s.Include(&docs.Pack{Pages: "*.md"})
}

// Site is the documentation in docs/, with the palette picker its look page shows and the widget and redirect its content page shows.
func Site() quire.Site {
	return quire.Site{
		Identity: model.Identity{Name: "Quire", Author: "Lee Hickey", Description: "Composable parts for static and live sites in Go."},
		Feature:  site.FeatureFunc(declare),
		Options:  []site.Option{site.WithPalette(palette.Ember), site.WithPalettePicker()},
	}
}
