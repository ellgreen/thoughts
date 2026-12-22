package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/ellgreen/thoughts/internal/chat"
	"github.com/ellgreen/thoughts/internal/store"
)

type fakePoster struct {
	mu   sync.Mutex
	sent []chat.Message
	err  error
}

func (f *fakePoster) Kind(string) (chat.Kind, error) { return chat.Slack, nil }

func (f *fakePoster) Post(_ context.Context, _ string, m chat.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, m)
	return nil
}

const testHook = "https://hooks.slack.com/services/T0/B0/very-secret"

func teamRetro(t *testing.T, a *app) (store.Team, store.Retro) {
	t.Helper()
	ctx := context.Background()
	u, err := a.store.SignIn(ctx, store.Identity{Provider: "name", Name: "Priya"})
	if err != nil {
		t.Fatal(err)
	}
	team, err := a.store.CreateTeam(ctx, "Platform", "")
	if err != nil {
		t.Fatal(err)
	}
	r, err := a.store.CreateRetro(ctx, u.ID, store.NewRetro{Title: "Sprint 41", TeamID: team.ID, Columns: []store.ColumnInput{{Title: "Went well"}, {Title: "Try next"}}})
	if err != nil {
		t.Fatal(err)
	}
	return team, r
}

func TestTeamChatNeverReturnsTheWebhook(t *testing.T) {
	a := testApp(t)
	teamRetro(t, a)
	cookie := sessionFrom(t, serve(a, post("/api/auth/name", `{"name":"Sam"}`)))
	do := func(method, path, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.AddCookie(cookie)
		return serve(a, r)
	}

	if rec := do(http.MethodPut, "/api/teams/platform/chat", `{"url":"https://169.254.169.254/latest"}`); rec.Code != http.StatusBadRequest {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	put := do(http.MethodPut, "/api/teams/platform/chat", `{"url":"`+testHook+`"}`)
	page := do(http.MethodGet, "/api/teams/platform", "")
	for _, rec := range []*httptest.ResponseRecorder{put, page} {
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"kind":"slack"`) || strings.Contains(rec.Body.String(), "very-secret") {
			t.Fatalf("%d %s", rec.Code, rec.Body)
		}
	}
	if rec := do(http.MethodDelete, "/api/teams/platform/chat", ""); rec.Code != http.StatusNoContent {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := do(http.MethodPost, "/api/teams/platform/chat/test", ""); rec.Code != http.StatusBadRequest {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := serve(a, httptest.NewRequest(http.MethodPut, "/api/teams/platform/chat", strings.NewReader(`{}`))); rec.Code != http.StatusUnauthorized {
		t.Fatalf("signed out: %d", rec.Code)
	}
}

func TestPostingActions(t *testing.T) {
	a := testApp(t)
	fake := &fakePoster{}
	a.chat, a.publicURL = fake, "https://thoughts.example.com"
	team, r := teamRetro(t, a)
	ctx := context.Background()
	srv := httptest.NewServer(a.handler())
	defer srv.Close()
	priya, sam := join(t, srv, a, "Priya", r.ID), join(t, srv, a, "Sam", r.ID)

	if priya.board.Chat != nil {
		t.Fatal("chat offered before the team is connected")
	}
	if err := a.store.SetTeamWebhook(ctx, team.ID, "slack", testHook); err != nil {
		t.Fatal(err)
	}
	priya.do("note.add", map[string]string{"columnId": r.Columns[0].ID, "content": "A private grumble"})
	if msg := priya.do("actions.post", map[string]string{}); msg == "" {
		t.Fatal("posted before discussing")
	}
	for _, s := range []string{"group", "vote", "discuss"} {
		priya.do("stage.set", map[string]string{"stage": s})
	}
	if msg := priya.do("actions.post", map[string]string{}); msg == "" {
		t.Fatal("posted with no actions")
	}
	priya.do("action.add", map[string]string{"what": "Fix the flaky test", "who": "Jo", "dueOn": "2026-10-24"})
	priya.do("action.add", map[string]string{"what": "Already sorted"})
	priya.do("action.done", map[string]any{"id": priya.board.Actions[1].ID, "done": true})

	fake.err = errors.New("unreachable")
	if msg := priya.do("actions.post", map[string]string{}); !strings.Contains(msg, "Slack") {
		t.Fatalf("failed post said %q", msg)
	}
	fake.err = nil
	if msg := priya.do("actions.post", map[string]string{}); msg != "" {
		t.Fatalf("a failed post blocks the next: %s", msg)
	}
	if len(fake.sent) != 1 {
		t.Fatalf("sent %d", len(fake.sent))
	}
	m := fake.sent[0]
	if len(m.Items) != 1 || m.Items[0] != (chat.Item{What: "Fix the flaky test", Detail: "Jo, by Sat 24 Oct"}) || m.LinkURL != "https://thoughts.example.com/retros/"+r.ID {
		t.Errorf("message = %+v", m)
	}

	posted := priya.board.Chat.PostedAt
	if posted == "" {
		t.Fatal("the board doesn't say it was posted")
	}
	if msg := sam.do("actions.post", map[string]string{"postedAt": ""}); msg != "Someone else just posted these." || len(fake.sent) != 1 {
		t.Fatalf("second press: %q, sent %d", msg, len(fake.sent))
	}
	if msg := sam.do("actions.post", map[string]string{"postedAt": posted}); msg != "" || len(fake.sent) != 2 {
		t.Fatalf("posting again on purpose: %q, sent %d", msg, len(fake.sent))
	}
}

func TestReminders(t *testing.T) {
	a := testApp(t)
	fake := &fakePoster{}
	a.chat = fake
	team, r := teamRetro(t, a)
	ctx := context.Background()
	add := func(what, due string) store.Action {
		x, err := a.store.AddAction(ctx, r.ID, store.ActionInput{What: what, Who: "Jo", DueOn: due})
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	add("Write the runbook", "2026-10-24")
	add("Name an owner", "2026-10-24")
	add("Not yet", "2026-10-25")
	_ = a.store.SetActionDone(ctx, r.ID, add("Finished", "2026-10-24").ID, true)
	at := func(day, hour int) time.Time { return time.Date(2026, 10, day, hour, 0, 0, 0, time.UTC) }

	a.remind(ctx, at(23, 10))
	if len(fake.sent) != 0 {
		t.Fatal("reminded a team with no webhook")
	}
	_ = a.store.SetTeamWebhook(ctx, team.ID, "slack", testHook)
	a.remind(ctx, at(23, 8))
	a.remind(ctx, at(22, 10))
	if len(fake.sent) != 0 {
		t.Fatalf("reminded early: %+v", fake.sent)
	}
	a.remind(ctx, at(23, 9))
	_ = a.store.RemoveTeamWebhook(ctx, team.ID)
	_ = a.store.SetTeamWebhook(ctx, team.ID, "slack", testHook)
	a.remind(ctx, at(23, 15))
	if len(fake.sent) != 1 || len(fake.sent[0].Items) != 2 || fake.sent[0].LinkURL != "" || fake.sent[0].Items[0].Detail != "Jo, from Sprint 41" {
		t.Fatalf("sent = %+v", fake.sent)
	}
	a.remind(ctx, at(24, 9))
	if len(fake.sent) != 2 || fake.sent[1].Items[0].What != "Not yet" {
		t.Fatalf("next day: %+v", fake.sent)
	}
}

func TestRemindersStopWithTheServer(t *testing.T) {
	a := testApp(t)
	a.chat = &fakePoster{}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { a.remindDaily(ctx); close(done) }()
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("still running")
	}
}
