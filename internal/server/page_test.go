package server

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/pressbed/thoughts/internal/web"
)

func getPage(path string) *http.Request { return httptest.NewRequest(http.MethodGet, path, nil) }

func TestRetroPreviewsSayNothingAboutTheRetro(t *testing.T) {
	f := newSummaryFixture(t, "Layoffs")
	real := f.app.page(getPage("/retros/" + f.retro.ID))
	for _, path := range []string{"/retros/00000000-0000-7000-8000-000000000000", "/retros/" + f.retro.ID + "/summary", "/login?redirect=%2Fretros%2F" + f.retro.ID} {
		if got := f.app.page(getPage(path)); !reflect.DeepEqual(got, real) {
			t.Errorf("%s: %+v, want %+v", path, got, real)
		}
	}
	if real.Title != invitePage.Title || real.Status != 0 {
		t.Fatalf("page = %+v", real)
	}
	for _, path := range []string{"/", "/t/secret-team", "/tags/secret-tag"} {
		if got := f.app.page(getPage(path)); got.Title != appPage.Title || got.Description != appPage.Description {
			t.Errorf("%s: %+v", path, got)
		}
	}
}

func TestSharedSummaryPreview(t *testing.T) {
	f := newSummaryFixture(t, "Sprint 41")
	path := "/s/" + f.share(t)
	p := f.app.page(getPage(path))
	if p.Title != "Sprint 41: what we'll do" || p.Description != "1 action from the retro, and what got the votes." || !p.NoIndex || p.Status != 0 {
		t.Fatalf("page = %+v", p)
	}
	f.as(http.MethodDelete, "/api/retros/"+f.retro.ID+"/summary/link")
	for _, dead := range []string{path, "/s/WRONG", "/s/", "/s/" + f.retro.ID} {
		if p := f.app.page(getPage(dead)); p.Status != http.StatusNotFound || strings.Contains(p.Title, "Sprint") || !p.NoIndex {
			t.Errorf("%s: %+v", dead, p)
		}
	}
}

func TestPreviewImageAddress(t *testing.T) {
	image := func(a *app, host, proto string) string {
		r := getPage("/")
		r.Host = host
		r.Header.Set("X-Forwarded-Proto", proto)
		return a.page(r).Image
	}
	a := testApp(t)
	for _, tt := range []struct{ host, proto, want string }{
		{"retro.example.com", "https", "https://retro.example.com/preview.png"},
		{"localhost:3000", "", "http://localhost:3000/preview.png"},
		{"[::1]:3000", "", "http://[::1]:3000/preview.png"},
		{`x"><script>`, "", ""},
		{"user@evil.example", "", ""},
		{"", "", ""},
	} {
		if got := image(a, tt.host, tt.proto); got != tt.want {
			t.Errorf("%q: %q, want %q", tt.host, got, tt.want)
		}
	}
	a.publicURL = "https://thoughts.example.com"
	if got := image(a, "evil.example", ""); got != "https://thoughts.example.com/preview.png" {
		t.Errorf("with a public URL: %q", got)
	}
}

func TestBundledPagesCarryTheirPreview(t *testing.T) {
	if !web.Bundled() {
		t.Skip("needs -tags bundled")
	}
	f := newSummaryFixture(t, `<b>"Sprint" & co</b>`)
	rec := serve(f.app, getPage("/s/"+f.share(t)))
	if body := rec.Body.String(); rec.Code != http.StatusOK || !strings.Contains(body, `og:title" content="&lt;b&gt;&#34;Sprint&#34; &amp; co&lt;/b&gt;: what we`) {
		t.Fatalf("%d %s", rec.Code, body)
	}
	if rec := serve(f.app, getPage("/s/WRONG")); rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), `<div id="root">`) {
		t.Fatalf("dead link: %d %s", rec.Code, rec.Body)
	}
}
