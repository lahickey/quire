package model

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/lahickey/quire/model/radix"
)

func apca(t *testing.T, text, bg string) float64 {
	t.Helper()
	y := func(hex string) float64 {
		var r, g, b uint8
		if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
			t.Fatalf("%s: %v", hex, err)
		}
		c := func(v uint8) float64 { return math.Pow(float64(v)/255, 2.4) }
		l := 0.2126729*c(r) + 0.7151522*c(g) + 0.0721750*c(b)
		if l < 0.022 {
			l += math.Pow(0.022-l, 1.414)
		}
		return l
	}
	yt, yb := y(text), y(bg)
	if yb > yt {
		return ((math.Pow(yb, 0.56)-math.Pow(yt, 0.57))*1.14 - 0.027) * 100
	}
	return ((math.Pow(yb, 0.65)-math.Pow(yt, 0.62))*1.14 + 0.027) * 100
}

func TestPalettes(t *testing.T) {
	accents := map[string]string{}
	for _, p := range Palettes {
		name := p.Name
		p.Check()
		for _, mode := range []string{"dark", "light"} {
			steps := func(hue string) [12]string {
				if mode == "dark" {
					return radix.Scales[hue].Dark
				}
				return radix.Scales[hue].Light
			}
			n := steps(p.Neutral)
			page := 0
			if mode == "light" {
				page = 1
			}
			for _, r := range p.Roles() {
				text := steps(r.Hue)[10]
				for _, bg := range n[page : page+2] {
					// APCA Lc 60 is the floor for body text; 59.5 allows for hex rounding.
					if lc := math.Abs(apca(t, text, bg)); lc < 59.5 {
						t.Errorf("%s %s: %s-11 %s on %s is Lc %.1f, under 60", name, mode, r.Name, text, bg, lc)
					}
				}
			}
		}
		if prev, ok := accents[p.Accent]; ok {
			t.Errorf("%s and %s share an accent", prev, name)
		}
		accents[p.Accent] = name
	}
	twice := PaletteEmber
	twice.Spot = twice.Warn
	for name, p := range map[string]Palette{"a misspelt hue": {Neutral: "slte"}, "a hue in two roles": twice} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error(name + " loaded")
				}
			}()
			p.Check()
		}()
	}
}

func TestTags(t *testing.T) {
	tags := Tags{"lang": {"go", "c"}, "gfx": {" Vulkan "}}
	doc := func(tags ...string) []Document { return []Document{{Slug: "a", Meta: Meta{Tags: tags}}} }
	col, err := Collect(Spec{ID: "x", Tags: tags}, doc("Go", "vulkan"), false)
	if err != nil {
		t.Fatal(err)
	}
	if got := col.Tags(col.Docs()[0]); got[0].Kind != "lang" || got[1].Kind != "gfx" {
		t.Errorf("kinds %v", got)
	}
	if _, err := Collect(Spec{ID: "x", Tags: tags}, doc("golang"), false); err == nil {
		t.Error("a tag outside the vocabulary loaded")
	}
}

func TestExtraIsReadStrictly(t *testing.T) {
	type product struct {
		Links []Link `yaml:"links"`
	}
	docs := []Document{{Slug: "a", Meta: Meta{Extra: map[string]any{"links": []any{map[string]any{"label": "Site", "url": "/x"}}}}}}
	col, err := Collect(Spec{ID: "x"}, docs, false)
	if err != nil {
		t.Fatal(err)
	}
	got, err := col.Extra[product]()
	if err != nil || len(got["a"].Links) != 1 || got["a"].Links[0].URL != "/x" {
		t.Fatalf("extra %+v, %v", got, err)
	}
	if _, err := col.Extra[struct{}](); err == nil {
		t.Error("a key the type does not have was read")
	}
}

func TestLadderIsTheMaster(t *testing.T) {
	for _, c := range []struct {
		master int
		want   []int
	}{
		{2400, []int{64, 128, 232, 408, 680, 1096, 1704, 2400}},
		{1704, []int{64, 128, 232, 408, 680, 1096, 1704}},
		{1100, []int{64, 128, 232, 408, 680, 1100}},
		{50, []int{50}},
	} {
		got := Ladder(c.master)
		if !slices.Equal(got, c.want) {
			t.Errorf("Ladder(%d) = %v, want %v", c.master, got, c.want)
		}
		if slices.Max(got) != c.master {
			t.Errorf("Ladder(%d) tops at %d, not the master", c.master, slices.Max(got))
		}
	}
}

func TestDefaultOrderIsPriorityThenNewestThenSlug(t *testing.T) {
	newer := Date{Time: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)}
	docs := []Document{{Slug: "b"}, {Slug: "new", Meta: Meta{Date: newer}}, {Slug: "a"}, {Slug: "up", Meta: Meta{Priority: 1}}}
	for range 2 {
		col, err := Collect(Spec{ID: "x"}, slices.Clone(docs), false)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, d := range col.Docs() {
			got = append(got, d.Slug)
		}
		if want := []string{"up", "new", "a", "b"}; !slices.Equal(got, want) {
			t.Errorf("read as %v, sorted %v, want %v", docs, got, want)
		}
		slices.Reverse(docs)
	}
}
