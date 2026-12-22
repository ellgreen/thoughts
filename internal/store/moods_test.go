package store

import (
	"testing"
	"time"
)

func (f *fixture) moods(t *testing.T, retroID string, moods ...int) {
	t.Helper()
	for _, m := range moods {
		u, err := f.s.SignIn(f.ctx, Identity{Provider: "name", Name: "Someone"})
		if err != nil {
			t.Fatal(err)
		}
		if err := f.s.SetMood(f.ctx, retroID, u.ID, m); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMoodCanChangeOnlyWhileReflecting(t *testing.T) {
	f := newFixture(t)
	for _, bad := range []int{0, 6, -1} {
		if err := f.s.SetMood(f.ctx, f.retro.ID, f.sam, bad); !isProblem(err) {
			t.Fatalf("mood %d: %v", bad, err)
		}
	}
	_ = f.s.SetMood(f.ctx, f.retro.ID, f.sam, 2)
	if err := f.s.SetMood(f.ctx, f.retro.ID, f.sam, 4); err != nil {
		t.Fatal(err)
	}
	if got := f.board(t).Moods; len(got) != 1 || got[0] != (MoodRow{UserID: f.sam, Mood: 4}) {
		t.Fatalf("moods = %+v", got)
	}
	f.stage(t, Group)
	if err := f.s.SetMood(f.ctx, f.retro.ID, f.sam, 5); !isProblem(err) {
		t.Fatalf("changed after reflecting: %v", err)
	}
	f.stage(t, Reflect)
	if err := f.s.SetMood(f.ctx, f.retro.ID, f.sam, 5); !isProblem(err) {
		t.Fatalf("changed after going back: %v", err)
	}
}

func TestTeamMoodsKeepSmallAndOpenRetrosOut(t *testing.T) {
	f := newFixture(t)
	team, _ := f.s.CreateTeam(f.ctx, "Platform", "")
	start := time.Date(2026, 10, 21, 10, 0, 0, 0, time.UTC)
	retro := func(day int, title string, unlisted bool, moods ...int) Retro {
		f.s.now = func() time.Time { return start.AddDate(0, 0, day) }
		r, err := f.s.CreateRetro(f.ctx, f.priya, NewRetro{Title: title, TeamID: team.ID, Unlisted: unlisted, Columns: []ColumnInput{{Title: "a"}, {Title: "b"}}})
		if err != nil {
			t.Fatal(err)
		}
		f.moods(t, r.ID, moods...)
		return r
	}
	shown := []Retro{retro(0, "First", false, 2, 3, 4), retro(3, "Second", false, 5, 5, 4, 4)}
	for _, r := range append(shown, retro(1, "Too few", false, 1, 1), retro(2, "Unlisted", true, 1, 1, 1)) {
		if err := f.s.SetStage(f.ctx, r.ID, Group); err != nil {
			t.Fatal(err)
		}
	}
	retro(4, "Still reflecting", false, 1, 1, 1)

	got, err := f.s.TeamMoods(f.ctx, team.ID)
	if err != nil || len(got) != 2 {
		t.Fatalf("moods = %+v, %v", got, err)
	}
	if got[0].RetroID != shown[0].ID || got[0].Average != 3 || got[1].RetroID != shown[1].ID || got[1].Average != 4.5 || got[1].Count != 4 {
		t.Fatalf("moods = %+v", got)
	}
}
