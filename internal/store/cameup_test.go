package store

import (
	"testing"
	"time"
)

type past struct {
	title, note string
	unlisted    bool
	stop        Stage
	actions     []string
}

func (f fixture) teamRetro(t *testing.T, teamID string, p past) Retro {
	t.Helper()
	r, err := f.s.CreateRetro(f.ctx, f.priya, NewRetro{Title: p.title, Columns: []ColumnInput{{Title: "Good"}, {Title: "Bad"}}, TeamID: teamID, Unlisted: p.unlisted})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.AddNote(f.ctx, r.ID, f.priya, r.Columns[0].ID, p.note); err != nil {
		t.Fatal(err)
	}
	for _, what := range p.actions {
		if _, err := f.s.AddAction(f.ctx, r.ID, ActionInput{What: what, Who: "Jo"}); err != nil {
			t.Fatal(err)
		}
	}
	for _, st := range []Stage{Group, Vote, Discuss} {
		if p.stop != "" && st.index() > p.stop.index() {
			break
		}
		if err := f.s.SetStage(f.ctx, r.ID, st); err != nil {
			t.Fatal(err)
		}
	}
	return r
}

func TestCameUp(t *testing.T) {
	f := newFixture(t)
	day := time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC)
	f.s.now = func() time.Time { day = day.Add(time.Hour); return day }
	team, _ := f.s.CreateTeam(f.ctx, "Payments", "")
	other, _ := f.s.CreateTeam(f.ctx, "Search", "")

	first := f.teamRetro(t, team.ID, past{title: "Sprint 1", note: "CI is flaky", actions: []string{"Quarantine flaky CI tests", "Book the summer party"}})
	f.teamRetro(t, team.ID, past{title: "Sprint 2", note: "Lunch was nice"})
	f.teamRetro(t, team.ID, past{title: "Secret", note: "Flaky CI", unlisted: true})
	f.teamRetro(t, team.ID, past{title: "Abandoned", note: "Flaky CI", stop: Vote})
	f.teamRetro(t, other.ID, past{title: "Not ours", note: "Flaky CI"})
	third := f.teamRetro(t, team.ID, past{title: "Sprint 3", note: "Flaky CI again"})
	now := f.teamRetro(t, team.ID, past{title: "Sprint 4", note: "Flaky CI"})
	f.teamRetro(t, team.ID, past{title: "Sprint 5", note: "Flaky CI"})

	found, err := f.s.CameUp(f.ctx, now.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 1 {
		t.Fatalf("found = %+v", found)
	}
	for _, list := range found {
		if len(list) != 2 || list[0].Retro.ID != third.ID || list[1].Retro.ID != first.ID {
			t.Fatalf("list = %+v", list)
		}
		if a := list[1].Actions; len(a) != 1 || a[0].What != "Quarantine flaky CI tests" {
			t.Fatalf("actions = %+v", a)
		}
	}

	if found, err := f.s.CameUp(f.ctx, first.ID); err != nil || len(found) != 0 {
		t.Fatalf("the first time: %+v, %v", found, err)
	}
}

func TestCameUpWaitsForDiscussAndATeam(t *testing.T) {
	f := newFixture(t)
	if _, err := f.s.CameUp(f.ctx, f.retro.ID); !isProblem(err) {
		t.Fatalf("while reflecting: %v", err)
	}
	f.stage(t, Group, Vote)
	if _, err := f.s.CameUp(f.ctx, f.retro.ID); !isProblem(err) {
		t.Fatalf("while voting: %v", err)
	}
	f.stage(t, Discuss)
	if found, err := f.s.CameUp(f.ctx, f.retro.ID); err != nil || len(found) != 0 {
		t.Fatalf("without a team: %+v, %v", found, err)
	}
	if _, err := f.s.CameUp(f.ctx, "nope"); err != ErrNotFound {
		t.Fatalf("no such retro: %v", err)
	}
}
