package main

import (
	"net/url"
	"strings"
	"time"
)

// Site-wide settings. Edit these during the design pass.
type Site struct {
	Title       string
	Description string
	BaseURL     string // no trailing slash
	Author      string
	Twitter     string // handle without @, optional
	// OGEndpoint is the base URL of the Cloudflare Worker in worker/ that
	// renders share images. Empty means pages ship without og:image.
	OGEndpoint string
}

var site = Site{
	Title:       "Chris Van Pelt",
	Description: "A showcase and playground. Interactive explainers, small tools, a few talks, and the occasional post.",
	BaseURL:     "https://cvp.sh",
	Author:      "Chris Van Pelt",
	Twitter:     "",
	OGEndpoint:  "",
}

// Meta describes a single page for <title>, canonical, OpenGraph and Twitter tags.
type Meta struct {
	Title       string
	Description string
	Path        string // site-relative, starts and ends with "/"
	Type        string // "website" or "article"
	Image       string // optional explicit image (absolute or site-relative)
	Published   time.Time
	Updated     time.Time
}

func (m Meta) FullTitle() string {
	if m.Title == "" || m.Title == site.Title {
		return site.Title
	}
	return m.Title + " · " + site.Title
}

func (m Meta) OGTitle() string {
	if m.Title == "" {
		return site.Title
	}
	return m.Title
}

func (m Meta) Desc() string {
	if m.Description == "" {
		return site.Description
	}
	return m.Description
}

func (m Meta) URL() string { return absURL(m.Path) }

func (m Meta) OGType() string {
	if m.Type == "" {
		return "website"
	}
	return m.Type
}

// ImageURL returns the share image: an explicit image if set, otherwise the
// worker-rendered card for this page (worker reads this page's own meta tags).
func (m Meta) ImageURL() string {
	if m.Image != "" {
		return absURL(m.Image)
	}
	if site.OGEndpoint == "" || !strings.HasSuffix(m.Path, "/") {
		return ""
	}
	return strings.TrimRight(site.OGEndpoint, "/") + m.Path + "og.png"
}

func absURL(p string) string {
	if u, err := url.Parse(p); err == nil && u.IsAbs() {
		return p
	}
	return site.BaseURL + "/" + strings.TrimLeft(p, "/")
}

// Host is the bare domain shown under the name in the sidebar.
func (s Site) Host() string {
	if u, err := url.Parse(s.BaseURL); err == nil {
		return u.Host
	}
	return s.BaseURL
}

func yearNow() string { return time.Now().Format("2006") }
