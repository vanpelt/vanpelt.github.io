---
title: Hello, world
description: A placeholder post that exercises the build pipeline, the prose styles and a web-component embed.
date: 2026-11-28
draft: true
---

This post is a **draft**, so it only appears with `-drafts` (which `make dev` turns on). It's here to check the [prose styles](/) and the embed pipeline.

## Embeds

Posts are Markdown, and any custom element in `components/` can be used inline. Try dragging this number sideways: <cvp-scrub><input type="number" value="42" min="0" max="100" step="1" aria-label="Example value"></cvp-scrub>. Without JavaScript it is still a plain number field.

## The usual suspects

- Markdown via goldmark (GFM tables, task lists, footnotes[^1])
- Pages rendered by templ components
- Styles compiled by Tailwind

> Use 1px hairlines and no cards.

```go
func main() { fmt.Println("hello") }
```

| Thing | Where |
| --- | --- |
| Design tokens | `styles/site.css` |
| Components | `components/<tag>/` |

[^1]: Like this one.
