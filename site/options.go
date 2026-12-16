package site

import (
	"io/fs"
	"log/slog"
	"strings"

	"github.com/lahickey/quire/model"
	"github.com/lahickey/quire/model/palette"
)

// Option is what has to be known before a feature runs. Everything else a site says, it says in its own feature.
type Option func(*settings)

func WithDev(on bool) Option {
	return func(s *settings) { s.dev = on }
}

// WithPlace puts the site somewhere other than the top of the address space it is served from.
// Nothing the site or its features write changes: their addresses are placed coming in and going out.
func WithPlace(p model.Place) Option {
	return func(s *settings) { s.chrome.Place = p }
}

// WithAlias is a host the site used to have. A request on it goes to the same path at the site's own address, and one for its root to home,
// an address of the box's own site or a whole URL, unless home is empty.
func WithAlias(host, home string) Option {
	return func(s *settings) {
		if s.aliases == nil {
			s.aliases = map[string]string{}
		}
		s.aliases[strings.ToLower(host)] = home
	}
}

// WithLog is where the site and its services write. The default is slog's own.
func WithLog(l *slog.Logger) Option {
	return func(s *settings) { s.log = l }
}

func WithDrafts(on bool) Option {
	return func(s *settings) { s.drafts = on }
}

// WithFeatures declares features beneath the site's own, in order, so what they set is in place before it runs.
func WithFeatures(fs ...Feature) Option {
	return func(s *settings) { s.features = append(s.features, fs...) }
}

func WithPalette(p palette.Palette) Option {
	return func(s *settings) { s.palette = p }
}

func WithPalettePicker(ps ...palette.Palette) Option {
	return func(s *settings) {
		if len(ps) == 0 {
			ps = palette.All
		}
		s.chrome.Palettes = ps
	}
}

// WithFonts is the font set the site draws in, in place of its look's: a description, fonts.json, and the faces it names.
// It is an option so that it is settled before any pack draws with it.
func WithFonts(fsys fs.FS) Option {
	return func(s *settings) { s.fontSet = fsys }
}

func WithScale(scale model.Scale) Option {
	return func(s *settings) { s.chrome.Scale = scale }
}

func WithIcons(fsys fs.FS, names ...string) Option {
	return func(s *settings) {
		for _, n := range names {
			s.icons = append(s.icons, asset{fsys: fsys, name: n})
		}
	}
}

func WithTheme(t model.Theme) Option {
	return func(s *settings) { s.chrome.Theme = t }
}

func WithBrand(name string) Option {
	return func(s *settings) { s.chrome.Brand = name }
}

func WithSiteCard(c model.ShareCard) Option {
	return func(s *settings) { s.siteCard = &c }
}
