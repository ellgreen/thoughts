package server

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/ellgreen/thoughts/internal/store"
	"github.com/ellgreen/thoughts/internal/web"
)

var (
	appPage = web.Page{
		Title:       "thoughts",
		Description: "Retros where everyone writes first and reads later.",
	}
	// Chat apps fetch a link without signing in, so this can't say which
	// retro it is, or whether there is one.
	invitePage = web.Page{
		Title:       "You're invited to a retro",
		Description: "Write your thoughts first. Nobody can read them until everyone moves on.",
	}
	linkOffPage = web.Page{
		Title:       "A retro summary",
		Description: "This link isn't on.",
		NoIndex:     true,
		Status:      http.StatusNotFound,
	}
)

func (a *app) page(r *http.Request) web.Page {
	p := a.pageFor(r)
	if origin := a.origin(r); origin != "" {
		p.Image = origin + "/preview.png"
	}
	return p
}

func (a *app) pageFor(r *http.Request) web.Page {
	if token, ok := strings.CutPrefix(r.URL.Path, "/s/"); ok {
		return a.sharedPage(r, strings.TrimSuffix(token, "/"))
	}
	if strings.HasPrefix(r.URL.Path, "/retros/") || r.URL.Path == "/login" && strings.HasPrefix(r.URL.Query().Get("redirect"), "/retros/") {
		return invitePage
	}
	return appPage
}

func (a *app) sharedPage(r *http.Request, token string) web.Page {
	b, err := a.store.SharedBoard(r.Context(), token)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			slog.ErrorContext(r.Context(), "reading a shared summary for its preview", "err", err)
		}
		return linkOffPage
	}
	s := publicSummary(b)
	return web.Page{
		Title:       s.Title + ": what we'll do",
		Description: fmt.Sprintf("%d %s from the retro, and what got the votes.", len(s.Actions), plural(len(s.Actions), "action", "actions")),
		NoIndex:     true,
	}
}

var plainHost = regexp.MustCompile(`^([A-Za-z0-9.-]+|\[[0-9A-Fa-f:.]+\])(:[0-9]{1,5})?$`)

// origin is empty when there's no public URL and the Host header isn't one a
// browser would send.
func (a *app) origin(r *http.Request) string {
	if a.publicURL != "" {
		return a.publicURL
	}
	if !plainHost.MatchString(r.Host) {
		return ""
	}
	u := url.URL{Scheme: "http", Host: r.Host}
	if a.https(r) {
		u.Scheme = "https"
	}
	return u.String()
}
