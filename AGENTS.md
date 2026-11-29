# AGENTS.md

Guidance for coding agents working on cvp.sh. The README covers the layout,
build and embeds; this file covers the conventions to keep.

## Web standards

Before writing or changing HTML, CSS or client-side JS, use the
**modern-web-guidance** skill (`.agents/skills/modern-web-guidance`): search for
the pattern, retrieve the guide, and follow it. Web platform features move
faster than training data.

**Browser support:** Baseline *Widely available* features are fine to use
directly. *Newly available* or not-yet-Baseline features (scroll-driven
animations, `@property`, `field-sizing`, …) are allowed only as progressive
enhancement: gate them with `@supports` or feature detection so the page
still reads and works without them. No polyfills, no runtime dependencies.

House rules:

- **Static first.** Pages are server-rendered HTML from templ + goldmark. No
  framework, no bundler, no client-side routing. JavaScript is for
  enhancement only, and the page must still work without it.
- **JS lives in web components.** Put behaviour in `components/<tag>/element.js`
  (see the README). The build loads a component only on pages that use it, so
  don't add global `<script>` tags. Clean up listeners in
  `disconnectedCallback` (an `AbortController` works well).
- **Design tokens only.** Colours and fonts come from the tokens in
  `styles/site.css`. Tailwind's default palette and fonts are cleared, so use
  `bg`, `fg`, `desc`, `label`, `meta`, `rule`, `rule-soft`, `accent`, `cvp` and
  `font-serif` / `font-mono`. The site is always dark, including its "light"
  scheme.
- **Layout from the container.** Cards size themselves with container queries
  (`container-type: inline-size`, `cqi` units), not viewport breakpoints.
  Clamp fluid type, with a maximum no more than 2.5× its minimum.
- **Motion is optional.** Anything that moves (parallax, hover tilt) sits
  behind `prefers-reduced-motion: no-preference`, and pointer effects only
  react to `pointerType === "mouse"`. Use the individual `translate` /
  `rotate` / `scale` properties so effects compose, and give elements an
  identity value up front.
- **Images:** always set `width` / `height`. Load the likely LCP image with
  `fetchpriority="high"` and everything else with `loading="lazy"`.
  Decorative images get `alt=""`.
- **Semantics:** a whole-card link wraps an `<article>`, and the card holds no
  other interactive elements. Use headings in order and real lists for lists.
- **SEO tags** (`layout.templ` `MetaTags`): the OG worker reads `og:title`,
  `og:description`, `og:type`, `og:url`, `og:site_name`, `twitter:site` and
  `article:published_time` back out of built pages, so keep those names.

Check visual changes in a browser before calling them done: `make dev`, then
http://localhost:7331.

## Cloudflare: use the `cf` CLI

Use Cloudflare's [`cf`](https://developers.cloudflare.com/cf/) CLI for all
Cloudflare work. The **cf-cli** skill (`.agents/skills/cf-cli`) explains it.
Don't add a Wrangler config: `worker/` was migrated from Wrangler to
`worker/cloudflare.config.ts`. `cf` delegates bundling to Wrangler internally,
so `wrangler` stays as a dev dependency, but don't run it directly. The only
exceptions are commands `cf` lacks, such as `npx wrangler tail vanpelt-og`.

- **Find commands:** `cf cli search "<the task>"`, then `<command> --help` or
  `cf schema <command>`. Don't translate Wrangler commands from memory.
- **Preview first:** run `--dry-run` before any command that changes something,
  and `cf deploy --dry-run` before `cf deploy`.
- **Worker:** `cd worker && cf deploy` publishes `vanpelt-og` on the custom
  domain `og.cvp.sh`. `make og` runs it locally on :8787 (via `cf dev`), with
  `SITE_ORIGIN` pointed at the local site on :8080.
- **Edge cache:** rendered cards are cached for 24h per URL, and the worker
  also caches the page HTML it reads for 5 minutes. After a page's title or
  description changes (and the Pages deploy has finished), purge **both** the
  page and its card, or the card is re-rendered from stale HTML:

  ```bash
  cf cache purge -z cvp.sh --dry-run --body '{"files":["https://cvp.sh/<path>","https://og.cvp.sh/<path>og.png"]}'
  cf cache purge -z cvp.sh --force   --body '{"files":["https://cvp.sh/<path>","https://og.cvp.sh/<path>og.png"]}'
  ```

  `--force` is needed in a non-interactive shell; without it the command
  prints `Aborted.` and changes nothing.

### DNS (zone `cvp.sh`)

`cvp.sh` is served by **GitHub Pages**, not by Cloudflare:

- The apex has A records `185.199.108–111.153` and AAAA records
  `2606:50c0:8000–8003::153`, and `www` is a CNAME to `vanpelt.github.io`.
  All of them are **DNS-only (not proxied)**, so GitHub can issue and renew
  the HTTPS certificate. Don't turn the proxy on.
- `og.cvp.sh` is the Worker's custom domain. `cf deploy` manages it, so don't
  edit it by hand.
- The Pages custom domain is set in the repo settings. There is no `CNAME` file
  because Pages deploys from the workflow (`.github/workflows/pages.yml`).
