---
title: Packs
summary: A look and its pages, ready made. The docs pack is this one.
---

A pack is a site's Go somebody else wrote: collections, pages, styles and features, shipped together.
It is a [feature](./features.md) with no name, as a site's own is, so a site hands it to `Run` or includes it in its own, and writes content.

## The docs pack

`pack/docs` makes a documentation site: a landing page, the documents beside a sidebar, and search.
A documentation site is this much Go:

```go
package main

import (
  "github.com/lahickey/quire"
  "github.com/lahickey/quire/model"
  "github.com/lahickey/quire/pack/docs"
)

func main() {
  quire.Run(model.Identity{Name: "Example", BaseURL: "https://example.com"}, &docs.Pack{})
}
```

Everything else is in `content/`.

`quire new --from docs mysite` starts one. See [Getting started](./getting-started.md#start-from-an-example).

### The landing page

`content/index.md` is the landing page and the site's settings. Every field is optional.

```yaml
---
kicker: Composable parts for static and live sites in Go
title: A folder of markdown in. A finished website out.
lede: One or two sentences under the title.
install: go get github.com/lahickey/quire
repo: https://github.com/lahickey/quire
footer: Quire is MIT licensed.
docs:
  title: Documentation
  summary: The line under the heading of /docs.
  sections:
    - title: Start here
      pages: [getting-started]
    - title: Authoring
      pages: [content, pictures, look]
---
```

- `title` is the headline. Without it the headline is the site's name.
- `install` is drawn as a shell command.
- `repo` puts a Source link in the nav, beside the two buttons and in the footer. Each is a [`ui.Link`](./look.md#links), so a repository on GitHub gets its mark.
- `footer` replaces the footer's text. Without it the footer is Quire's.
- `docs.sections` is the sidebar. See below.

The body of the file is drawn below the hero, as any document is.
The cards on a landing page are a [`cards` fence](./content.md#cards) in that body, so a picture or a recording goes above them by being written first.
[`examples/5-docs`](https://github.com/lahickey/quire/tree/master/examples/5-docs) has one.

The two buttons go to the first document and to `/docs`.

An `index.md` with no `title` has no landing page, and `/` leads to the first document. That suits docs whose project is introduced somewhere else, such as a product page on another site: `index.md` then holds only `docs` and `footer`.

### The sidebar

A document in `content/docs` has a `title` and a `summary`, and says nothing about where it sits.
The sidebar is `docs.sections` in `index.md`: each section's `title`, and its `pages` by file name.
The order written there is the order of the sidebar, the index and the pager, so moving a page is an edit to one line.

A document that no section lists fails the load, and so does a name with no document. A section with no `title` has no heading.

The documents can sit beside `index.md` in place of a folder of their own, as they do when a repository's `docs/` is the content folder: `&docs.Pack{Pages: "*.md"}`. Their addresses are under `/docs` either way.

### Replacing a page

`Pack` has a field for each page, and nil is the default of the same name:

```go
&docs.Pack{Item: myItem}
```

`Home`, `Index` and `Item` are the pages, and `docs.Sidebar` is there for one that still wants it.
Each draws a body, and is handed a `*docs.Book`: the collection of documents, with `Section(d)` for the section `index.md` puts a document in.

### Widgets and CSS

The documents take the site's [widgets](./content.md#widgets), added with `SetWidget` as for any site, before the pack is included.

The pack's CSS is in the `pack` layer, so the site's own sheets win over it.
The page beside the sidebar is a [region](./look.md#scripts), so the sidebar is not redrawn when a link in it is followed. A page of your own keeps that by putting `data-region="docs"` on its content, as the defaults do.
