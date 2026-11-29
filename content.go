package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
	"gopkg.in/yaml.v3"
)

type Post struct {
	Title       string    `yaml:"title"`
	Description string    `yaml:"description"`
	Date        time.Time `yaml:"date"`
	Updated     time.Time `yaml:"updated"`
	Image       string    `yaml:"image"`
	Slug        string    `yaml:"slug"`
	Draft       bool      `yaml:"draft"`

	HTML string `yaml:"-"`
}

func (p Post) Path() string { return "/posts/" + p.Slug + "/" }

func (p Post) Meta() Meta {
	return Meta{
		Title:       p.Title,
		Description: p.Description,
		Path:        p.Path(),
		Type:        "article",
		Image:       p.Image,
		Published:   p.Date,
		Updated:     p.Updated,
	}
}

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Footnote, extension.Typographer),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
	goldmark.WithRendererOptions(html.WithUnsafe()), // our own content; allow raw HTML
)

var datePrefix = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-`)

func loadPosts(dir string, drafts bool) ([]Post, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil, err
	}
	var posts []Post
	for _, f := range files {
		p, err := loadPost(f)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		if p.Draft && !drafts {
			continue
		}
		posts = append(posts, p)
	}
	sort.Slice(posts, func(i, j int) bool { return posts[i].Date.After(posts[j].Date) })
	return posts, nil
}

func loadPost(path string) (Post, error) {
	var p Post
	src, err := os.ReadFile(path)
	if err != nil {
		return p, err
	}
	front, body, err := splitFrontMatter(src)
	if err != nil {
		return p, err
	}
	if err := yaml.Unmarshal(front, &p); err != nil {
		return p, fmt.Errorf("front matter: %w", err)
	}
	if p.Title == "" {
		return p, fmt.Errorf("front matter: title is required")
	}
	if p.Slug == "" {
		p.Slug = datePrefix.ReplaceAllString(strings.TrimSuffix(filepath.Base(path), ".md"), "")
	}
	var buf bytes.Buffer
	if err := md.Convert(body, &buf); err != nil {
		return p, err
	}
	p.HTML = buf.String()
	return p, nil
}

func splitFrontMatter(src []byte) (front, body []byte, err error) {
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	if !bytes.HasPrefix(src, []byte("---\n")) {
		return nil, src, nil
	}
	rest := src[4:]
	end := bytes.Index(rest, []byte("\n---\n"))
	if end < 0 {
		return nil, nil, fmt.Errorf("unterminated front matter")
	}
	return rest[:end], rest[end+5:], nil
}
