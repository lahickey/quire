// Package docs is a pack: a documentation site made from content/index.md and content/docs/*.md, or the documents Pages names.
// A landing page, the documents beside a sidebar, and search.
package docs

import (
	"cmp"
	"context"
	"embed"
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	"github.com/lahickey/quire/feature/search"
	"github.com/lahickey/quire/model"
	"github.com/lahickey/quire/pack/base/searchui"
	"github.com/lahickey/quire/pack/base/ui"
	"github.com/lahickey/quire/site"
)

//go:embed *.css
var css embed.FS

// Section is one heading of the sidebar and the documents under it, by slug, in order.
type Section struct {
	Title string   `yaml:"title"`
	Pages []string `yaml:"pages"`
}

// Landing is the frontmatter of content/index.md. Its body is drawn below the hero.
// With no title there is no landing page, and / leads to the first document: for docs whose project is introduced elsewhere.
type Landing struct {
	Kicker  string `yaml:"kicker"`
	Title   string `yaml:"title"`
	Lede    string `yaml:"lede"`
	Install string `yaml:"install"`
	Repo    string `yaml:"repo"`
	Footer  string `yaml:"footer"`
	Docs    struct {
		Title    string    `yaml:"title"`
		Summary  string    `yaml:"summary"`
		Sections []Section `yaml:"sections"`
	} `yaml:"docs"`
}

// Book is the documents, and the section index.md puts each in.
type Book struct {
	*model.Collection
	sections map[string]string
}

// Pack's page fields each replace one page; nil is the default of the same name.
// Pages is where the documents are, as a pattern under the content folder: docs/*.md when empty.
// A repo whose content folder is its docs folder gives *.md, so index.md sits beside the documents.
type Pack struct {
	Pages string
	Home  func(model.Identity, Landing, string, *Book) templ.Component
	Index func(*Book) templ.Component
	Item  func(*Book, model.Document) templ.Component
}

type group struct {
	Title string
	Docs  []model.Document
}

func (b *Book) Section(d model.Document) string { return b.sections[d.Slug] }

// cards is a card for each document, labelled with its section.
func (b *Book) cards(ctx context.Context) []ui.CardData {
	cards := ui.DocCards(ctx, b.Collection, b.Docs())
	for i, d := range b.Docs() {
		cards[i].Kicker = b.Section(d)
	}
	return cards
}

func groups(b *Book) []group {
	var out []group
	for _, d := range b.Docs() {
		if title := b.Section(d); len(out) == 0 || out[len(out)-1].Title != title {
			out = append(out, group{Title: title})
		}
		out[len(out)-1].Docs = append(out[len(out)-1].Docs, d)
	}
	return out
}

func (p *Pack) Name() string { return "" }

func (p *Pack) Declare(s *site.Site) error {
	l, body, err := s.Document[Landing]("index.md")
	if err != nil {
		return err
	}
	order, sections := map[string]int{}, map[string]string{}
	for _, s := range l.Docs.Sections {
		for _, slug := range s.Pages {
			if _, twice := order[slug]; twice {
				return fmt.Errorf("index.md lists %q twice", slug)
			}
			order[slug], sections[slug] = len(order), s.Title
		}
	}
	home, index, item := p.Home, p.Index, p.Item
	if home == nil {
		home = Home
	}
	if index == nil {
		index = Index
	}
	if item == nil {
		item = Item
	}
	c, err := s.Collection(model.Spec{
		ID:          "docs",
		Markdown:    p.Pages,
		Title:       cmp.Or(l.Docs.Title, "Documentation"),
		Description: l.Docs.Summary,
		Sort:        func(a, b model.Document) int { return cmp.Compare(order[a.Slug], order[b.Slug]) },
	})
	if err != nil {
		return err
	}
	for _, d := range c.Docs() {
		if _, listed := order[d.Slug]; !listed {
			return fmt.Errorf("%s is not in a section of index.md", d.Path)
		}
	}
	for slug := range order {
		if _, ok := c.Get(slug); !ok {
			return fmt.Errorf("index.md lists %q, which is not a document in docs", slug)
		}
	}
	s.AddStylesheets(css, "docs.css")
	s.AddStylesheetsAt(model.WidthWide, css, "docs-wide.css")
	if l.Repo != "" {
		s.AddNavEnd(ui.Link(source(l.Repo), "site-repo label"))
		s.AddFooterLinks(source(l.Repo))
	}
	if l.Footer != "" {
		s.SetFooterText(l.Footer)
	}
	book := &Book{c, sections}
	s.AddCollectionPages(c, index(book), func(d model.Document) templ.Component { return item(book, d) })
	if l.Title != "" {
		s.AddPage(model.PageSpec{Title: s.Identity().Name, Path: "/"}, home(s.Identity(), l, body, book))
	} else if c.Len() > 0 {
		s.AddRoute("GET", "/{$}", http.RedirectHandler(c.Href(c.Docs()[0]), http.StatusFound).ServeHTTP)
	}
	found := search.New("/search", searchui.Look())
	found.Add(c)
	return s.Include(found)
}
