package main

// Web-component embeds: the "MDX" of this site, without JSX.
//
// Any page (a templ page or a Markdown post) can use a custom element such as
// <cvp-scrub>. Each one lives in components/<tag>/:
//
//	element.js     the custom element, served as /components/<tag>.js and only
//	               loaded (as a module) on pages that use the tag
//	template.html  optional; inlined into every instance as a Declarative
//	               Shadow DOM <template shadowrootmode="open">, so the
//	               component is styled before any JS runs
//
// Using a custom element that has no component directory fails the build, so
// typos don't ship silently.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
)

const componentsDir = "components"

type component struct {
	tag      string
	script   string // site path of element.js, or ""
	template []byte // Declarative Shadow DOM contents, or nil
}

var customTag = regexp.MustCompile(`<([a-z][a-z0-9]*(?:-[a-z0-9]+)+)[\s/>]`)

func loadComponents() (map[string]component, error) {
	dirs, err := os.ReadDir(componentsDir)
	if os.IsNotExist(err) {
		return map[string]component{}, nil
	} else if err != nil {
		return nil, err
	}
	out := map[string]component{}
	for _, d := range dirs {
		if !d.IsDir() {
			continue
		}
		tag := d.Name()
		if !customTag.MatchString("<" + tag + ">") {
			return nil, fmt.Errorf("components/%s: not a valid custom element name (needs a hyphen)", tag)
		}
		c := component{tag: tag}
		if _, err := os.Stat(filepath.Join(componentsDir, tag, "element.js")); err == nil {
			c.script = "/components/" + tag + ".js"
		}
		if b, err := os.ReadFile(filepath.Join(componentsDir, tag, "template.html")); err == nil {
			c.template = bytes.TrimSpace(b)
		}
		out[tag] = c
	}
	return out, nil
}

// copyComponentScripts publishes each element.js as /components/<tag>.js.
func copyComponentScripts(comps map[string]component, out string) error {
	for _, c := range comps {
		if c.script == "" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(componentsDir, c.tag, "element.js"))
		if err != nil {
			return err
		}
		dst := filepath.Join(out, c.script)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// enhance finds the custom elements a rendered page uses, inlines their
// Declarative Shadow DOM templates and adds their module scripts to <head>.
func enhance(page []byte, comps map[string]component) ([]byte, error) {
	used := map[string]bool{}
	for _, m := range customTag.FindAllSubmatch(page, -1) {
		used[string(m[1])] = true
	}
	if len(used) == 0 {
		return page, nil
	}
	tags := make([]string, 0, len(used))
	for t := range used {
		tags = append(tags, t)
	}
	sort.Strings(tags)

	var scripts bytes.Buffer
	for _, tag := range tags {
		c, ok := comps[tag]
		if !ok {
			return nil, fmt.Errorf("unknown custom element <%s>: add components/%s/", tag, tag)
		}
		if c.template != nil {
			open := regexp.MustCompile(`<` + regexp.QuoteMeta(tag) + `(\s[^>]*)?>`)
			dsd := append(append([]byte(`<template shadowrootmode="open">`), c.template...), []byte(`</template>`)...)
			page = open.ReplaceAllFunc(page, func(m []byte) []byte {
				return append(append([]byte{}, m...), dsd...)
			})
		}
		if c.script != "" {
			fmt.Fprintf(&scripts, `<script type="module" src="%s"></script>`, c.script)
		}
	}
	if scripts.Len() > 0 {
		page = bytes.Replace(page, []byte("</head>"), append(scripts.Bytes(), []byte("</head>")...), 1)
	}
	return page, nil
}
