package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestSPA(t *testing.T) {
	h := spa{fstest.MapFS{
		"index.html":           {Data: []byte("<!doctype html><!--preview-->placeholder<!--/preview-->app")},
		"favicon.svg":          {Data: []byte("<svg></svg>")},
		"assets/index-abc.js":  {Data: []byte("js")},
		"assets/fonts/x.woff2": {Data: []byte("font")},
	}, func(*http.Request) Page { return Page{Title: "thoughts"} }}
	tests := []struct {
		path, body, cache string
	}{
		{"/", "app", "no-cache"},
		{"/retros/3f2a3b8e-8a8e-4c4e-9a59-7d0c1e1f2a3b", "app", "no-cache"},
		{"/tags/platform", "app", "no-cache"},
		{"/login?redirect=%2Fretros%2Fx", "app", "no-cache"},
		{"/favicon.svg", "<svg></svg>", "no-cache"},
		{"/assets/index-abc.js", "js", "immutable"},
		{"/assets", "app", "no-cache"},
	}
	for _, tt := range tests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), tt.body) || !strings.Contains(rec.Header().Get("Cache-Control"), tt.cache) {
			t.Errorf("%s: %d %q cache=%q", tt.path, rec.Code, rec.Body, rec.Header().Get("Cache-Control"))
		}
	}
}

func TestPagesAreDescribed(t *testing.T) {
	files := fstest.MapFS{"index.html": {Data: []byte("<head><!--preview-->placeholder<!--/preview--></head>app")}}
	h := spa{files, func(r *http.Request) Page {
		return Page{Title: `"><script>alert(1)</script>`, Description: "A & B", Image: "https://thoughts.example.com/preview.png", NoIndex: true, Status: http.StatusNotFound}
	}}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/s/x", nil))
	body := rec.Body.String()
	if rec.Code != http.StatusNotFound || rec.Header().Get("X-Robots-Tag") != "noindex" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	if strings.Contains(body, "<script>") || strings.Contains(body, "placeholder") || !strings.HasSuffix(body, "</head>app") {
		t.Fatalf("body = %s", body)
	}
	for _, want := range []string{
		`property="og:title" content="&#34;&gt;&lt;script&gt;alert(1)&lt;/script&gt;"`,
		`name="description" content="A &amp; B"`,
		`property="og:image" content="https://thoughts.example.com/preview.png"`,
		`name="twitter:card" content="summary_large_image"`,
		`name="robots" content="noindex"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s in %s", want, body)
		}
	}
}

func TestIndexHasAPlaceForItsDescription(t *testing.T) {
	index, err := os.ReadFile("../../ui/index.html")
	if err != nil {
		t.Fatal(err)
	}
	if start, end := strings.Index(string(index), blockStart), strings.Index(string(index), blockEnd); start < 0 || end < start {
		t.Fatal("ui/index.html has lost its preview markers")
	}
}

func TestWithoutTheUIEveryPageSaysSo(t *testing.T) {
	if Bundled() {
		t.Skip("built with the UI")
	}
	rec := httptest.NewRecorder()
	Handler(func(*http.Request) Page { return Page{Title: "Sprint 41"} }).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/s/x", nil))
	if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "Sprint 41") {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
