# cvp.sh

Personal homepage and playground, served at https://cvp.sh from this repo's
GitHub Pages site. [templ](https://templ.guide) components and
[goldmark](https://github.com/yuin/goldmark) Markdown are rendered by a small
Go program; styles are Tailwind v4, compiled by the standalone CLI (no Node in
the site build). GitHub Actions builds and deploys `main`.

The previous HubPress-era site lives at the `legacy-hubpress` tag.

## Layout

| Path | What |
| --- | --- |
| `site.go` | Site config (title, base URL, OG worker endpoint) and page `Meta` |
| `projects.go` | Playground projects and talks shown on the home page |
| `layout.templ` | HTML shell, sidebar, and all SEO / OpenGraph / Twitter / JSON-LD tags |
| `pages.templ` | Home, post and 404 pages |
| `styles/site.css` | Tailwind entry: design tokens, component styles, CSS-only parallax |
| `content/posts/*.md` | Posts with YAML front matter (`title`, `date`, `description`, `image`, `draft`) |
| `components/<tag>/` | Web-component embeds usable from any page or post (see below) |
| `static/` | Copied as-is into the output |
| `main.go`, `components.go` | The build: pages, embeds, CSS, `feed.xml`, `sitemap.xml` |
| `scripts/tailwind.sh` | Fetches the pinned, checksum-verified Tailwind CLI into `.bin/` |
| `worker/` | Cloudflare Worker that renders share images |

## Develop

Needs Go 1.24+ (templ runs via `go tool`) and curl (first build fetches Tailwind).

```bash
make dev     # live reload at http://localhost:7331, drafts included
make build   # production build into ./public
```

The dev server proxies `/sparky/` to the live site, since the
[sparky](https://github.com/vanpelt/sparky) project pages are served there.

## Styling

`styles/site.css` follows shadcn's Tailwind v4 shape: raw tokens on `:root`
(dark, plus a lifted "light" that stays dark), exposed with `@theme inline` as
`bg`, `fg`, `desc`, `label`, `meta`, `rule`, `rule-soft`, `accent` and `cvp`.
Tailwind's default palette and fonts are cleared, so utilities can only use the
design's colours and its two faces (`font-serif` Newsreader, `font-mono` Geist
Mono). The design's named classes sit in `@layer components`, so a utility on
the same element wins.

## Embeds: Markdown + web components

Posts are Markdown, and raw HTML passes through, so any custom element works
inline, MDX-style but with no JSX or framework:

```md
Drag this: <cvp-scrub><input type="number" value="42" min="0" max="100" aria-label="Rate"></cvp-scrub>
```

Each component is a folder in `components/` named after its tag:

- `element.js` defines the custom element. It is published as
  `/components/<tag>.js` and loaded as a module only on pages that use the tag.
- `template.html` (optional) is inlined into every instance as Declarative
  Shadow DOM, so the component is styled before any JS runs.

A tag with no component folder fails the build. Build components as
progressive enhancements of real HTML (as `cvp-scrub` does with a native
number input), so they still work without JS.

## Share images

Every page gets `og:*`, `twitter:*` and JSON-LD tags, and `og:image` points at
`https://og.cvp.sh/<page path>/og.png` (`site.OGEndpoint`). That Worker
(`worker/`) fetches the page from the live site, reads its meta tags and renders
a 1200×630 PNG in the site's type and colours, cached at the edge for a day.
Text comes from published pages only, so the worker can't be used to render
arbitrary text and needs no secret.

The worker is a [`cf`](https://developers.cloudflare.com/cf/) project
(`worker/cloudflare.config.ts`), not Wrangler.

```bash
cd worker && npm install
make og                                                   # worker on :8787, reading pages from :8080
go run . -drafts -og http://localhost:8787 -serve :8080   # site on :8080, pointing at the local worker
cd worker && cf deploy --dry-run && cf deploy             # deploy (needs `cf auth login`)
```
