# [cvp.sh](https://cvp.sh/)

Chris Van Pelt’s personal site. The [Playground](https://cvp.sh/#playground)
collects interactive explainers and small tools, alongside
[writing](https://cvp.sh/#writing) and [talks](https://cvp.sh/#talks).

This repo builds the static site for GitHub Pages and contains the Cloudflare
Worker that renders share images. The interactive projects and slide decks
live in [Sparky](https://github.com/vanpelt/sparky), a separate GitHub Pages
project served under the same domain.

## Where to make a change

| What you see | Where to edit |
| --- | --- |
| [Homepage](https://cvp.sh/) projects and talks | [projects.go](projects.go) controls order, links, images and featured placement. |
| [Posts](https://cvp.sh/#writing) | [content/posts/](content/posts/) holds Markdown. [content.go](content.go) reads front matter and renders it with goldmark. |
| Site title, author, URLs and share defaults | [site.go](site.go) |
| Navigation, page layout and metadata | [layout.templ](layout.templ) defines the shared shell. [pages.templ](pages.templ) renders the homepage, posts and 404. |
| Colours, typography and layout | [styles/site.css](styles/site.css) defines the Tailwind v4 tokens and component styles. |
| [Spencer at /home](https://cvp.sh/home/) | [static/home/](static/home/) holds the full-window wrapper, tiger icons and [sunset share card](static/home/spencer-sunset.jpg). |
| [Spencer player](https://cvp.sh/sparky/tools/spencer/) | [Sparky’s tools/spencer/](https://github.com/vanpelt/sparky/tree/main/tools/spencer) contains the scene, audio and controls. |
| Generated share cards | [worker/src/index.ts](worker/src/index.ts) renders the images served by `og.cvp.sh`. |

The featured card for **The view from my childhood** links directly to
`/sparky/tools/spencer/`. The short URL `/home/` embeds that same player in
an iframe. Publishing Spencer in Sparky updates both views without a rebuild
here. Changing the featured project leaves `/home/` pointing at Spencer.

## Run locally

Use the Go version in [go.mod](go.mod) (currently 1.27.4), Make, Bash and
curl. Go manages [templ](https://templ.guide) as a tool.
[The Tailwind script](scripts/tailwind.sh) downloads and verifies the pinned
standalone CLI on first use. Set `TAILWIND` to an existing binary to override
it. Only the optional Worker needs Node.js.

To build the production site and check the Go code, run these commands
from the repo root.

```sh
make build
go vet ./...
```

`make build` runs `make generate` and then `go run . -out public`.
[main.go](main.go) **recreates the output directory** on each build.
It copies [static/](static/) verbatim, renders the pages, compiles CSS and
writes an [Atom feed](https://cvp.sh/feed.xml) of posts and a
[sitemap](https://cvp.sh/sitemap.xml) of the homepage and posts.
Git ignores both `public/` and generated `*_templ.go` files.

### Preview changes

```sh
make generate
go run . -drafts -serve :8080
```

Open [localhost:8080](http://localhost:8080/) to see drafts. The Go server
proxies `/sparky/` to the live site, so [Spencer](http://localhost:8080/home/)
shows the deployed player and requires a network connection.

For live reload, run `make dev` instead and open [localhost:7331](http://localhost:7331/).
If the watcher keeps restarting on changes to `public/components/`, use the
two commands above and restart after edits. Stop the server before rebuilding
into the same directory.

To inspect just the built files, serve `public/` with any static server,
for example `python3 -m http.server 8000 --directory public`. This skips
the Sparky proxy.

## Publish a post

Create a file such as `content/posts/2026-12-17-first-snow.md`.

```md
---
title: First snow
date: 2026-12-17
description: Watching the first flakes fall over the water tower.
draft: true
---

Write the post here.
```

The filename gives this post the URL `/posts/first-snow/` after the date
prefix is removed. Set `slug` to override it, `updated` for a revision date,
or `image` for a custom share image. Include a title and date in the front
matter even when the filename contains a date. Remove `draft: true` to
publish. Future-dated posts also publish immediately unless marked as drafts.

## Components and styling

Markdown can include raw HTML. The [draft example](content/posts/2026-11-28-hello-world.md)
uses `<cvp-scrub>` around a native number input, so it still works without
JavaScript. The homepage uses `<cvp-tilt>` on project cards.

Give each custom element a matching folder in [components/](components/).
[components.go](components.go) loads `element.js` as a module only on pages
that use the tag and inlines an optional `template.html` as Declarative
Shadow DOM. An unknown tag fails the build. Static files bypass this step.

Use the tokens in [styles/site.css](styles/site.css) for colours and type.
The Tailwind theme replaces the default palette and maps `font-serif` to
Newsreader and `font-mono` to Geist Mono. Both colour schemes stay dark.
Shared styles live in `@layer components` so utilities can override them.

## Share images

The homepage and posts default to a 1200 × 630 PNG generated from their
published metadata. For example, [Hello again](https://cvp.sh/posts/hello/)
gets [this card](https://og.cvp.sh/posts/hello/og.png). A post’s `image`
field takes precedence. The standalone `/home/` page sets its own metadata
and uses a static JPEG.

To preview generated cards, use npm and a Node.js version supported by the
locked `cf` CLI (for example, Node 24.22 or newer in the 24.x series).
Stop any preview server on port 8080 first. Start both terminals in the
repo root.

```sh
# Terminal 1 — build and serve pages that point to the local Worker
make generate
go run . -drafts -og http://localhost:8787 -serve :8080
```

```sh
# Terminal 2 — install, check and start the Worker
npm --prefix worker ci
npm --prefix worker run typecheck
make og
```

Open [the local card](http://localhost:8787/posts/hello/og.png). The Worker
reads the page from port 8080. In production it caches page HTML for five
minutes and cards for 24 hours. See [AGENTS.md](AGENTS.md) for cache purges
and DNS settings.

## Deployment

[Deploy site](.github/workflows/pages.yml) generates templates, runs
`go vet`, builds the site and uploads `public/` on pull requests, pushes to
`main` and manual runs. Only pushes to `main` and manual runs deploy to
GitHub Pages. The custom domain is configured in Pages settings.

Deploy the [Worker](worker/cloudflare.config.ts) separately after installing
its dependencies and authenticating with `cf`. From the repo root, run
`cd worker`, then `npx cf deploy --dry-run`. Review the output before
running `npx cf deploy`.

The previous HubPress site is archived at
[`legacy-hubpress`](https://github.com/vanpelt/vanpelt.github.io/tree/legacy-hubpress).
