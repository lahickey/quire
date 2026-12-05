package main

import (
	"encoding/json/v2"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/lahickey/quire/internal/measure"
	"github.com/lahickey/quire/libs/kit"
	"github.com/lahickey/quire/model"
	"github.com/lahickey/quire/model/fonts"
	"github.com/lahickey/quire/pack/base/convert/picture"
)

var completers = kit.Completers{
	"starters": func([]string) []string { return starters() },
}

// cli is the quire tool's command line.
type cli struct {
	Version kong.VersionFlag `short:"v" help:"Print the version and exit."`

	New    newCmd    `cmd:"" help:"Start a site from an example. The copy has its own go.mod, a Dockerfile and a justfile, and in it go run . serves the site and go run . bake bakes it."`
	Ingest ingestCmd `cmd:"" help:"Write a web master from a picture too big to commit: 8-bit, scaled down to the master's cap, with its EXIF, XMP and ICC profile stripped."`
	Fonts  fontsCmd  `cmd:"" help:"Write character widths into a font set. Diagrams are laid out from them."`

	Completion kit.Completion `cmd:"" help:"Tab completion for fish: quire completion > ~/.config/fish/completions/quire.fish."`
	Complete   kit.Complete   `cmd:"" name:"__complete" hidden:""`
}

type newCmd struct {
	Dir     string `arg:"" help:"The directory to make the site in, which must be empty or not there."`
	From    string `default:"site" complete:"starters" help:"The example to start from, with or without its number."`
	Module  string `help:"The site's module path. By default the directory's name."`
	Replace string `placeholder:"DIR" type:"path" help:"Build against the Quire checkout in DIR."`
	NoJust  bool   `help:"Write no justfile."`
}

type ingestCmd struct {
	Dir  string `arg:"" type:"path" help:"The folder the master goes in."`
	Name string `arg:"" help:"The picture's name."`
	File string `arg:"" type:"existingfile" help:"The source picture."`
}

type fontsCmd struct {
	Dir   string   `arg:"" type:"path" help:"The folder that holds fonts.json."`
	Faces []string `arg:"" help:"A TTF for each weight of a family, as text:400=inter-400.ttf or mono:400=mono.ttf."`
}

func humanBytes(n int) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1fMB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%dKB", n/(1<<10))
	}
	return fmt.Sprintf("%dB", n)
}

func (c *ingestCmd) Run() error {
	src, err := os.ReadFile(c.File)
	if err != nil {
		return err
	}
	m, written, err := picture.Ingest(c.Dir, c.Name, src)
	if err != nil {
		return err
	}
	fmt.Printf("%s %d×%d → %s\n", c.Name, m.W, m.H, filepath.Join(c.Dir, written))

	if m.SrcW > m.W || m.SrcH > m.H {
		fmt.Printf("  scaled down from %d×%d (%s source). The master caps at %d.\n",
			m.SrcW, m.SrcH, humanBytes(len(src)), model.MasterCap)
	}
	return nil
}

// Run writes into the folder's fonts.json how wide each family's characters
// are, from a TTF for each weight.
func (c *fontsCmd) Run() error {
	file := filepath.Join(c.Dir, fonts.File)
	set, err := fonts.Read(os.DirFS(c.Dir))
	if err != nil {
		return err
	}
	set.Text.Widths, set.Mono.Widths = map[int]fonts.Widths{}, map[int]fonts.Widths{}
	for _, arg := range c.Faces {
		face, ttf, _ := strings.Cut(arg, "=")
		family, weight, _ := strings.Cut(face, ":")
		w, err := strconv.Atoi(weight)
		fam := map[string]*fonts.Family{"text": &set.Text, "mono": &set.Mono}[family]
		if err != nil || fam == nil || ttf == "" {
			return fmt.Errorf("%s: not a face: one is text:400=<ttf> or mono:400=<ttf>", arg)
		}
		body, err := os.ReadFile(ttf)
		if err != nil {
			return err
		}
		var ranges []string
		for _, f := range fam.Faces {
			ranges = append(ranges, f.Range)
		}
		if fam.Widths[w], err = measure.Widths(body, ranges...); err != nil {
			return fmt.Errorf("%s: %w", ttf, err)
		}
		fmt.Printf("%s %d: %d characters that are not %d wide\n", fam.Name, w, len(fam.Widths[w].Of), fam.Widths[w].Default)
	}
	b, err := json.Marshal(set, json.Deterministic(true))
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(b, '\n'), 0o644)
}

func main() {
	log.SetFlags(0)
	var c cli
	ctx := kit.Parse(&c, "quire", "Starts a Quire site and prepares what one is built from. A site bakes itself when it runs: go run . bake bakes and exits.", completers)
	if err := ctx.Run(); err != nil {
		log.Fatalf("quire: %v", err)
	}
}
