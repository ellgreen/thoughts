package web

import (
	"cmp"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"strings"
)

// Page is what a link to one of the UI's pages looks like where it's pasted.
type Page struct {
	Title       string
	Description string
	// Image is an absolute URL, because chat apps don't resolve relative ones.
	Image   string
	NoIndex bool
	// Status is 200 when it's zero.
	Status int
}

const imageAlt = "The thoughts wordmark beside two notes, a hidden one and three votes"

func (p Page) tags() string {
	var b strings.Builder
	meta := func(attr, name, content string) {
		fmt.Fprintf(&b, "\n    <meta %s=\"%s\" content=\"%s\" />", attr, name, html.EscapeString(content))
	}
	meta("name", "description", p.Description)
	if p.NoIndex {
		meta("name", "robots", "noindex")
	}
	meta("property", "og:type", "website")
	meta("property", "og:site_name", "thoughts")
	meta("property", "og:title", p.Title)
	meta("property", "og:description", p.Description)
	card := "summary"
	if p.Image != "" {
		card = "summary_large_image"
		meta("property", "og:image", p.Image)
		meta("property", "og:image:width", "1200")
		meta("property", "og:image:height", "630")
		meta("property", "og:image:alt", imageAlt)
	}
	meta("name", "twitter:card", card)
	return b.String()
}

const (
	blockStart = "<!--preview-->"
	blockEnd   = "<!--/preview-->"
)

func (s spa) serveIndex(w http.ResponseWriter, r *http.Request) {
	index, err := fs.ReadFile(s.fs, "index.html")
	if err != nil {
		http.Error(w, "The UI is missing from this binary. Build it again.", http.StatusInternalServerError)
		return
	}
	p := s.page(r)
	before, rest, ok := strings.Cut(string(index), blockStart)
	_, after, closed := strings.Cut(rest, blockEnd)
	out := string(index)
	if ok && closed {
		out = before + strings.TrimLeft(p.tags(), "\n ") + after
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	if p.NoIndex {
		w.Header().Set("X-Robots-Tag", "noindex")
		w.Header().Set("Referrer-Policy", "no-referrer")
	}
	w.WriteHeader(cmp.Or(p.Status, http.StatusOK))
	_, _ = w.Write([]byte(out))
}
