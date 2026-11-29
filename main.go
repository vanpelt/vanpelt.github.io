// Command vanpelt.github.io builds the site into a directory of static files.
//
//	go tool templ generate && go run .           # build into ./public
//	go run . -drafts -serve :8080                # build with drafts and serve
package main

//go:generate go tool templ generate

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"flag"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/a-h/templ"
)

func main() {
	out := flag.String("out", "public", "output directory")
	drafts := flag.Bool("drafts", false, "include posts marked draft: true")
	serve := flag.String("serve", "", "after building, serve the output on this address (e.g. :8080)")
	og := flag.String("og", "", "override the OG image worker endpoint (e.g. http://localhost:8787)")
	flag.Parse()

	if *og != "" {
		site.OGEndpoint = *og
	}
	start := time.Now()
	if err := build(*out, *drafts); err != nil {
		log.Fatal(err)
	}
	log.Printf("built %s in %s", *out, time.Since(start).Round(time.Millisecond))

	if *serve != "" {
		log.Printf("serving %s on %s", *out, *serve)
		log.Fatal(http.ListenAndServe(*serve, http.FileServer(http.Dir(*out))))
	}
}

func build(out string, drafts bool) error {
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := copyDir("static", out); err != nil {
		return err
	}
	posts, err := loadPosts("content/posts", drafts)
	if err != nil {
		return err
	}

	if err := render(filepath.Join(out, "index.html"), HomePage(posts)); err != nil {
		return err
	}
	if err := render(filepath.Join(out, "404.html"), NotFoundPage()); err != nil {
		return err
	}
	for _, p := range posts {
		if err := render(filepath.Join(out, p.Path(), "index.html"), PostPage(p)); err != nil {
			return err
		}
	}
	if err := writeFeed(filepath.Join(out, "feed.xml"), posts); err != nil {
		return err
	}
	return writeSitemap(filepath.Join(out, "sitemap.xml"), posts)
}

func render(path string, c templ.Component) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return c.Render(context.Background(), f)
}

func copyDir(src, dst string) error {
	if _, err := os.Stat(src); os.IsNotExist(err) {
		return os.MkdirAll(dst, 0o755)
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		o, err := os.Create(target)
		if err != nil {
			return err
		}
		defer o.Close()
		_, err = io.Copy(o, in)
		return err
	})
}

// jsonLD returns a schema.org <script> block for the page.
func jsonLD(m Meta) string {
	author := map[string]any{"@type": "Person", "name": site.Author, "url": site.BaseURL + "/"}
	var data map[string]any
	if m.OGType() == "article" {
		data = map[string]any{
			"@context":      "https://schema.org",
			"@type":         "BlogPosting",
			"headline":      m.OGTitle(),
			"description":   m.Desc(),
			"url":           m.URL(),
			"datePublished": m.Published.Format(time.RFC3339),
			"author":        author,
		}
		if !m.Updated.IsZero() {
			data["dateModified"] = m.Updated.Format(time.RFC3339)
		}
	} else {
		data = map[string]any{
			"@context":    "https://schema.org",
			"@type":       "WebSite",
			"name":        site.Title,
			"description": m.Desc(),
			"url":         m.URL(),
			"author":      author,
		}
	}
	if img := m.ImageURL(); img != "" {
		data["image"] = img
	}
	b, _ := json.Marshal(data) // escapes <, > and & so it is safe inside <script>
	return `<script type="application/ld+json">` + string(b) + `</script>`
}

type atomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	Title   string      `xml:"title"`
	ID      string      `xml:"id"`
	Link    []atomLink  `xml:"link"`
	Updated string      `xml:"updated"`
	Author  atomAuthor  `xml:"author"`
	Entries []atomEntry `xml:"entry"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr,omitempty"`
}

type atomAuthor struct {
	Name string `xml:"name"`
}

type atomEntry struct {
	Title     string   `xml:"title"`
	ID        string   `xml:"id"`
	Link      atomLink `xml:"link"`
	Published string   `xml:"published"`
	Updated   string   `xml:"updated"`
	Summary   string   `xml:"summary,omitempty"`
	Content   atomText `xml:"content"`
}

type atomText struct {
	Type string `xml:"type,attr"`
	Body string `xml:",chardata"`
}

func writeFeed(path string, posts []Post) error {
	feed := atomFeed{
		Title:   site.Title,
		ID:      site.BaseURL + "/",
		Link:    []atomLink{{Href: site.BaseURL + "/"}, {Href: site.BaseURL + "/feed.xml", Rel: "self"}},
		Updated: time.Now().UTC().Format(time.RFC3339),
		Author:  atomAuthor{Name: site.Author},
	}
	if len(posts) > 0 {
		feed.Updated = latest(posts[0]).Format(time.RFC3339)
	}
	for _, p := range posts {
		u := absURL(p.Path())
		feed.Entries = append(feed.Entries, atomEntry{
			Title:     p.Title,
			ID:        u,
			Link:      atomLink{Href: u},
			Published: p.Date.Format(time.RFC3339),
			Updated:   latest(p).Format(time.RFC3339),
			Summary:   p.Description,
			Content:   atomText{Type: "html", Body: p.HTML},
		})
	}
	return writeXML(path, feed)
}

type urlSet struct {
	XMLName xml.Name `xml:"http://www.sitemaps.org/schemas/sitemap/0.9 urlset"`
	URLs    []sitemapURL
}

type sitemapURL struct {
	XMLName xml.Name `xml:"url"`
	Loc     string   `xml:"loc"`
	LastMod string   `xml:"lastmod,omitempty"`
}

func writeSitemap(path string, posts []Post) error {
	set := urlSet{URLs: []sitemapURL{{Loc: site.BaseURL + "/"}}}
	for _, p := range posts {
		set.URLs = append(set.URLs, sitemapURL{Loc: absURL(p.Path()), LastMod: latest(p).Format("2006-01-02")})
	}
	return writeXML(path, set)
}

func latest(p Post) time.Time {
	if p.Updated.After(p.Date) {
		return p.Updated
	}
	return p.Date
}

func writeXML(path string, v any) error {
	b, err := xml.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append([]byte(xml.Header), append(b, '\n')...), 0o644)
}
