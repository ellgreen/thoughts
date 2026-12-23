package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/pressbed/thoughts/internal/store"
)

func TestCameUpKeepsOldNotesAndAuthorsBack(t *testing.T) {
	a := testApp(t)
	ctx := context.Background()
	cookie := sessionFrom(t, serve(a, post("/api/auth/name", `{"name":"Priya"}`)))
	u, _ := a.store.SignIn(ctx, store.Identity{Provider: "name", Name: "Wilhelmina"})
	team, _ := a.store.CreateTeam(ctx, "Payments", "")
	retro := func(note string, to ...store.Stage) store.Retro {
		r, err := a.store.CreateRetro(ctx, u.ID, store.NewRetro{Title: "Sprint", TeamID: team.ID, Columns: []store.ColumnInput{{Title: "Good"}, {Title: "Bad"}}})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = a.store.AddNote(ctx, r.ID, u.ID, r.Columns[0].ID, note)
		_, _ = a.store.AddAction(ctx, r.ID, store.ActionInput{What: "Quarantine flaky CI tests", Who: "Bartholomew"})
		for _, s := range to {
			if err := a.store.SetStage(ctx, r.ID, s); err != nil {
				t.Fatal(err)
			}
		}
		return r
	}
	retro("Flaky CI ruined Tuesday", store.Group, store.Vote, store.Discuss)
	now := retro("Flaky CI", store.Group, store.Vote)
	get := func() *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, "/api/retros/"+now.ID+"/came-up", nil)
		r.AddCookie(cookie)
		return serve(a, r)
	}

	if rec := get(); rec.Code != http.StatusConflict || strings.Contains(rec.Body.String(), "Sprint") {
		t.Fatalf("while voting: %d %s", rec.Code, rec.Body)
	}
	if err := a.store.SetStage(ctx, now.ID, store.Discuss); err != nil {
		t.Fatal(err)
	}
	rec := get()
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, `"title":"Sprint"`) || !strings.Contains(body, `"state":"open"`) {
		t.Fatalf("%d %s", rec.Code, body)
	}
	for _, private := range []string{"Tuesday", "Wilhelmina", "Bartholomew"} {
		if strings.Contains(body, private) {
			t.Errorf("%q is in %s", private, body)
		}
	}
	if rec := serve(a, httptest.NewRequest(http.MethodGet, "/api/retros/"+now.ID+"/came-up", nil)); rec.Code != http.StatusUnauthorized {
		t.Fatalf("signed out: %d", rec.Code)
	}
}
