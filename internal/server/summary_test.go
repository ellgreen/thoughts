package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ellgreen/thoughts/internal/store"
)

type summaryFixture struct {
	app    *app
	cookie *http.Cookie
	retro  store.Retro
}

func newSummaryFixture(t *testing.T, title string) summaryFixture {
	t.Helper()
	a := testApp(t)
	ctx := context.Background()
	cookie := sessionFrom(t, serve(a, post("/api/auth/name", `{"name":"Priya Attended"}`)))
	sam, err := a.store.SignIn(ctx, store.Identity{Provider: "name", Name: "Sam Author"})
	if err != nil {
		t.Fatal(err)
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	team, err := a.store.CreateTeam(ctx, "Secret team", "")
	must(err)
	r, err := a.store.CreateRetro(ctx, sam.ID, store.NewRetro{Title: title, TeamID: team.ID, Tags: []string{"secret-tag"}, Columns: []store.ColumnInput{{Title: "Went well"}, {Title: "Try next"}}})
	must(err)
	named, err := a.store.AddNote(ctx, r.ID, sam.ID, r.Columns[0].ID, "Private words in a named group")
	must(err)
	unnamed, err := a.store.AddNote(ctx, r.ID, sam.ID, r.Columns[0].ID, "Private words on their own")
	must(err)
	must(a.store.SetStage(ctx, r.ID, store.Group))
	must(a.store.NameGroup(ctx, r.ID, named.GroupID, "Flaky CI"))
	must(a.store.SetStage(ctx, r.ID, store.Vote))
	must(a.store.CastVote(ctx, r.ID, named.GroupID, sam.ID, 1))
	must(a.store.CastVote(ctx, r.ID, unnamed.GroupID, sam.ID, 1))
	must(a.store.CastVote(ctx, r.ID, unnamed.GroupID, sam.ID, 1))
	must(a.store.SetStage(ctx, r.ID, store.Discuss))
	_, err = a.store.AddAction(ctx, r.ID, store.ActionInput{What: "Quarantine flaky tests", Who: "Jo", DueOn: "2026-10-31"})
	must(err)
	return summaryFixture{app: a, cookie: cookie, retro: r}
}

func (f summaryFixture) as(method, path string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, nil)
	r.AddCookie(f.cookie)
	return serve(f.app, r)
}

func (f summaryFixture) share(t *testing.T) string {
	t.Helper()
	rec := f.as(http.MethodPost, "/api/retros/"+f.retro.ID+"/summary/link")
	var body struct{ Path string }
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != http.StatusCreated {
		t.Fatalf("share: %d %s", rec.Code, rec.Body)
	}
	return strings.TrimPrefix(body.Path, "/s/")
}

func (f summaryFixture) public(token string) *httptest.ResponseRecorder {
	return serve(f.app, httptest.NewRequest(http.MethodGet, "/api/summaries/"+token, nil))
}

func TestSharedSummaryLeaksNothingFromTheRoom(t *testing.T) {
	f := newSummaryFixture(t, "Sprint 41")
	rec := f.public(f.share(t))
	if rec.Code != http.StatusOK || rec.Header().Get("X-Robots-Tag") != "noindex" {
		t.Fatalf("%d %v", rec.Code, rec.Header())
	}
	body := rec.Body.String()
	for _, leak := range []string{"Private", "Sam", "Priya", "Secret team", "secret-tag", "Went well", f.retro.ID, f.retro.Columns[0].ID} {
		if strings.Contains(body, leak) {
			t.Errorf("the public summary contains %q: %s", leak, body)
		}
	}
	for _, want := range []string{`"title":"Sprint 41"`, `{"title":"Flaky CI","votes":1}`, `"unnamed":1`, "Quarantine flaky tests", `"who":"Jo"`, `"dueOn":"2026-10-31"`} {
		if !strings.Contains(body, want) {
			t.Errorf("no %s in %s", want, body)
		}
	}
}

func TestSummaryInTheRoomNamesGroupsByTheirNote(t *testing.T) {
	f := newSummaryFixture(t, "Sprint 41")
	path := "/api/retros/" + f.retro.ID + "/summary"
	rec := f.as(http.MethodGet, path)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `[{"title":"Private words on their own","votes":2},{"title":"Flaky CI","votes":1}]`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if !strings.Contains(rec.Body.String(), `"shared":false`) {
		t.Fatalf("shared before anyone shared it: %s", rec.Body)
	}
	if err := f.app.store.SetStage(context.Background(), f.retro.ID, store.Vote); err != nil {
		t.Fatal(err)
	}
	if rec := f.as(http.MethodGet, path); rec.Code != http.StatusConflict {
		t.Fatalf("while voting: %d %s", rec.Code, rec.Body)
	}
}

func TestSummaryLinksNeedSomeoneSignedInAndCanBeTurnedOff(t *testing.T) {
	f := newSummaryFixture(t, "Sprint 41")
	link := "/api/retros/" + f.retro.ID + "/summary/link"
	for _, r := range []*http.Request{
		post(link, ""),
		httptest.NewRequest(http.MethodDelete, link, nil),
		httptest.NewRequest(http.MethodGet, "/api/retros/"+f.retro.ID+"/summary", nil),
	} {
		if rec := serve(f.app, r); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s signed out: %d", r.Method, r.URL.Path, rec.Code)
		}
	}
	token := f.share(t)
	if rec := f.as(http.MethodDelete, link); rec.Code != http.StatusNoContent {
		t.Fatalf("turn off: %d %s", rec.Code, rec.Body)
	}
	for _, dead := range []string{token, "WRONG", f.retro.ID} {
		if rec := f.public(dead); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d %s", dead, rec.Code, rec.Body)
		}
	}
}

func TestLogsLeaveOutTheShareToken(t *testing.T) {
	for path, want := range map[string]string{
		"/s/SECRET":             "/s/…",
		"/api/summaries/SECRET": "/api/summaries/…",
		"/api/retros/1/summary": "/api/retros/1/summary",
	} {
		if got := loggedPath(path); got != want {
			t.Errorf("loggedPath(%q) = %q, want %q", path, got, want)
		}
	}
}
