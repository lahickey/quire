# Developing Quire

## Tools

- Go 1.27 or later. templ runs as a Go tool from `go.mod`, so it needs no install.
- [just](https://just.systems) runs every task below.
- [golangci-lint](https://golangci-lint.run) and gopls, for `just check`.
- [wgo](https://github.com/bokwoon95/wgo), for `just dev`: `go install github.com/bokwoon95/wgo@latest`. Not `go tool wgo`, which double-fires SIGINT and orphans the server.
- [govulncheck](https://pkg.go.dev/golang.org/x/vuln/cmd/govulncheck), for `just release`.
- curl and jq, for `just deps`; `fuser`, for `just free`.

## Running

`just example [name]` runs an example on :8091, and `just examples` lists them.
`just dev [name]` adds live reload and drafts; generated `*_templ.go` is not a watch trigger.
`just site` lists the documentation site's recipes. `just site run` runs it, and `just site dev` adds live reload; `PORT` moves either off :8091.
`just lexis` lists the highlighter's recipes: `just lexis docs` rewrites the two pages made from the corpus, the languages and the benchmarks, and `just lexis diff go` lists where Lexis and Chroma disagree on a language.
`just site shots` retakes the screenshots and the recording the docs show of the examples; it needs chromium and vhs.
`just site deploy` bakes it, builds its image on this machine and deploys it to Fly; `just site build` stops at the image.
`just free` frees :8091 after a bad exit.

## Testing

`just test` regenerates templ, runs vet, golangci-lint and gopls, rejects a tab in any Markdown file, checks the converter fingerprints, then runs the tests.
`just fmt` turns each of those tabs into two spaces. GitHub draws a raw tab eight columns wide.
`examples/examples_test.go` makes a site from every example with `quire new`, then builds, bakes and fetches it, both as it runs in dev and as it ships; `-short` skips it.
`examples/scaffold` holds what `quire new` adds to a copy: the Dockerfile, `.dockerignore` and justfile.
Generated `*_templ.go` is committed, so `go run` works without templ.

`examples/` is the check that the easy path stays easy: if an example grows boilerplate, that boilerplate belongs in Quire.

## Dependencies

`just deps` updates every dependency to its latest compatible version: Go modules and tools, the fonts, and Datastar within 1.x. Review the diff before committing.

## Converter versions

A converter's `Version` is in the key of everything it makes.
`pack/base/convert/versions_test.go` runs each converter (markdown, mermaid, card, picture) over its inputs in `pack/base/convert/testdata`, and fails when what one makes has changed but its `Version` has not.
Bump that `Version`, which rebuilds exactly what the converter made in every site's next bake, then paste the table the test prints.
When only the inputs or a version changed, it asks for the table alone.

It sees only what the inputs use, so a converter feature gets an input when it is added.

## Releasing

`just release vX.Y.Z` runs every check and the tests, then tags `HEAD` on master. It prints the push rather than doing it.
It refuses when master has diverged from `origin/master`, which is what amending a pushed commit does.
