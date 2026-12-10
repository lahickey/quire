package site

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"slices"
	"strings"

	"github.com/a-h/templ"
	"github.com/lahickey/quire/model"
	"go.yaml.in/yaml/v3"
)

func front[T any](b model.BakedDocument) (T, error) {
	var v T
	dec := yaml.NewDecoder(strings.NewReader(b.Front))
	dec.KnownFields(true)
	if err := dec.Decode(&v); err != nil && !errors.Is(err, io.EOF) {
		return v, fmt.Errorf("%s: frontmatter: %w", b.Path, err)
	}
	return v, nil
}

// load names each document after its file, or after its folder when it is the index.md there, beneath under.
func load(under string, baked []model.BakedDocument) ([]model.Document, error) {
	out := make([]model.Document, 0, len(baked))
	bySlug := map[string]string{}
	for _, b := range baked {
		meta, err := front[model.Meta](b)
		if err != nil {
			return nil, err
		}
		slug := strings.TrimSuffix(path.Base(b.Path), path.Ext(b.Path))
		if slug == "index" {
			slug = path.Base(path.Dir(b.Path))
		}
		slug = under + slug
		if other, taken := bySlug[slug]; taken {
			return nil, fmt.Errorf("%s and %s share the slug %q", other, b.Path, slug)
		}
		bySlug[slug] = b.Path
		out = append(out, model.Document{Slug: slug, Path: b.Path, Meta: meta, HTML: b.HTML, Words: b.Words, Headings: b.Headings})
	}
	return out, nil
}

func (s *Site) documents(names []string) ([]model.BakedDocument, error) {
	s.read = true
	docs := make([]model.BakedDocument, len(names))
	for i, name := range names {
		var err error
		if docs[i], err = s.from.Document(name); err != nil {
			return nil, err
		}
		if docs[i].HTML, err = docs[i].Fill(s.fill); err != nil {
			return nil, err
		}
	}
	return docs, nil
}

// Names is the documents under the content root that match a pattern.
// A README.md is a note to whoever reads the folder, and never one of them.
func (s *Site) Names(pattern string) ([]string, error) {
	names, err := s.from.Names(pattern)
	return slices.DeleteFunc(names, func(name string) bool { return path.Base(name) == "README.md" }), err
}

// Document reads one file under the content root: its frontmatter into T, and its body as HTML.
func (s *Site) Document[T any](name string) (T, string, error) {
	var baked []model.BakedDocument
	names, err := s.from.Names(name)
	if err == nil {
		baked, err = s.documents(names)
	}
	if err == nil && len(baked) != 1 {
		err = fmt.Errorf("quire: markdown %s: no such file under the content root", name)
	}
	if err != nil {
		var none T
		return none, "", err
	}
	v, err := front[T](baked[0])
	return v, baked[0].HTML, err
}

func (s *Site) Markdown(name string) (templ.Component, error) {
	_, html, err := s.Document[map[string]any](name)
	return templ.Raw(html), err
}

func (s *Site) loaded(under string, names []string) ([]model.Document, error) {
	baked, err := s.documents(names)
	if err != nil {
		return nil, err
	}
	docs, err := load(under, baked)
	if err != nil {
		return nil, err
	}
	for i, d := range docs {
		if d.Meta.Picture == "" {
			continue
		}
		if docs[i].Picture, err = s.Picture(model.Resolve(d.Path, d.Meta.Picture)); err != nil {
			return nil, fmt.Errorf("%s: %w", d.Path, err)
		}
	}
	return docs, nil
}

// tree is the documents of a folder, named beneath under: each file in it, and each folder in it that holds an index.md, with that folder's own documents as its children.
// The folder's own index.md is not one of them.
func (s *Site) tree(folder, under string) ([]model.Document, error) {
	names, err := s.Names(folder + "/*.md")
	if err != nil {
		return nil, err
	}
	names = slices.DeleteFunc(names, func(name string) bool { return path.Base(name) == "index.md" })
	folders, err := s.Names(folder + "/*/index.md")
	if err != nil {
		return nil, err
	}
	docs, err := s.loaded(under, append(names, folders...))
	if err != nil {
		return nil, err
	}
	for i := len(names); i < len(docs); i++ {
		if docs[i].Children, err = s.tree(path.Dir(docs[i].Path), docs[i].Slug+"/"); err != nil {
			return nil, err
		}
	}
	return docs, nil
}

// Collection is the documents in a folder, as a tree: a folder in it that holds an index.md is a document, and the documents in that folder are its children.
// With a glob of its own it is the files that match, and flat.
func (s *Site) Collection(spec model.Spec) (*model.Collection, error) {
	var docs []model.Document
	var err error
	if spec.Markdown == "" {
		docs, err = s.tree(spec.ID, "")
	} else if names, e := s.Names(spec.Markdown); e != nil {
		err = e
	} else {
		docs, err = s.loaded("", slices.DeleteFunc(names, func(name string) bool { return path.Base(name) == "index.md" }))
	}
	if err != nil {
		return nil, err
	}
	return model.Collect(spec, docs, s.drafts)
}

// AddCollectionPages gives a collection its listing, at its address, and a page for each document, with the head data the collection has for each.
// A collection with nothing in it, as when every document is a draft, gets neither.
func (s *Site) AddCollectionPages(c *model.Collection, listing templ.Component, document func(model.Document) templ.Component) {
	if c.Len() == 0 {
		return
	}
	s.AddPage(c.Page(), listing)
	s.AddDocumentPages(c, func(d model.Document) (model.PageSpec, templ.Component) {
		return model.DocumentPage(c, d), document(d)
	})
}

// AddDocumentPages gives each of a collection's documents, at every depth, a page at its address, with its aliases leading there and its place in the sitemap.
// A page is drawn on its first request and kept.
func (s *Site) AddDocumentPages(col *model.Collection, page func(model.Document) (model.PageSpec, templ.Component)) {
	s.route("GET "+col.Path()+"/{slug...}", s.owner, func(w http.ResponseWriter, r *http.Request) {
		doc, ok := col.Get(r.PathValue("slug"))
		if !ok {
			if out, placed := w.(*placedWriter); placed {
				out.markup = nil
			}
			s.notFound404.ServeHTTP(w, r)
			return
		}
		s.render(s.page(page(doc)))(w, r)
	}).Shared = true
	for d := range col.All() {
		href := col.Href(d)
		if err := s.reserve("GET "+href, s.owner); err != nil {
			s.fail("%w", err)
		}
		for _, alias := range d.Meta.Aliases {
			if !strings.HasPrefix(alias, "/") {
				s.fail("%s: alias %q must start with /", d.Path, alias)
				continue
			}
			if err := s.claim("GET "+alias, s.owner, http.RedirectHandler(href, http.StatusMovedPermanently).ServeHTTP); err != nil {
				s.fail("%s: alias %w", d.Path, err)
			}
		}
		if !d.Meta.Draft {
			s.sitemap = append(s.sitemap, Loc{Path: href, LastMod: d.Meta.LastMod().ISO()})
		}
	}
}
