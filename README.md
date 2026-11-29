# vanpelt.github.io

Personal homepage, built with [templ](https://templ.guide) components and
[goldmark](https://github.com/yuin/goldmark) Markdown by a small Go program,
then deployed to GitHub Pages by GitHub Actions.

The previous HubPress-era site lives at the `legacy-hubpress` tag.

## Layout

| Path | What |
| --- | --- |
| `site.go` | Site config (title, base URL, OG worker endpoint) and page `Meta` |
| `layout.templ` | HTML shell plus all SEO / OpenGraph / Twitter / JSON-LD tags |
| `pages.templ` | Home, post and 404 pages |
| `content/posts/*.md` | Posts with YAML front matter (`title`, `date`, `description`, `image`, `draft`) |
| `static/` | Copied as-is into the output |
| `main.go` | The build: pages, `feed.xml` (Atom), `sitemap.xml` |
| `worker/` | Cloudflare Worker that renders share images |

## Develop

Needs Go 1.24+ (templ runs via `go tool`, no global install needed).

```bash
make dev     # live reload at http://localhost:7331, drafts included
make build   # production build into ./public
```

## Share images

Every page gets `og:*`, `twitter:*` and JSON-LD tags. When `site.OGEndpoint` is
set, `og:image` points at `<endpoint>/<page path>/og.png`. The worker fetches
that page from the live site, reads its meta tags and renders a 1200×630 PNG,
cached at the edge. Text comes from published pages only, so the worker can't
be used to render arbitrary text and needs no secret.

```bash
cd worker && npm install
make og                         # worker on :8787, reading from `make dev`'s :8080
go run . -drafts -og http://localhost:8787 -serve :8080   # point pages at the local worker
cd worker && npx wrangler deploy                          # deploy (needs a Cloudflare login)
```

Then set `OGEndpoint` in `site.go` to the deployed worker URL.
