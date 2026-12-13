# brnwb.com

Personal blog site at [www.brnwb.com](https://www.brnwb.com), built with a small
Go static site generator and deployed to GitHub Pages.

## Local development

With Go 1.27.5 or newer installed, start the local dev server:

```bash
go run . dev
```

This builds from `content/`, `layouts/`, and `static/` into `html/`, serves on
port `8080`, and reloads the browser after rebuilds.

Content is written in Djot with YAML frontmatter. Page chrome lives in Go
`html/template` layouts. Add posts as `content/posts/YYYY-MM-DD-slug.dj`.
Each document needs a YAML `title`. Posts may override `date` and `slug`,
set a `summary`, or use `draft: true` to skip publication.

Use an explicit Djot ID such as `{#about}` on the line before a heading
when the anchor needs to stay stable.

## Build

Create a production build:

```bash
go run . build
```

Each build replaces `html/`. Run `go test ./...` to check the generator.

## Content License

Unless otherwise noted, the written content published on `brnwb.com` is licensed
under
[Creative Commons Attribution-NonCommercial 4.0 International](https://creativecommons.org/licenses/by-nc/4.0/).
