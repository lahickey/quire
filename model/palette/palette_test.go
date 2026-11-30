package palette

import (
	"fmt"
	"math"
	"testing"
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
	for _, p := range All {
		name := p.Name
		p.Check()
		for _, mode := range []string{"dark", "light"} {
			steps := func(hue string) [12]string {
				if mode == "dark" {
					return Scales[hue].Dark
				}
				return Scales[hue].Light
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
	twice := Ember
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
