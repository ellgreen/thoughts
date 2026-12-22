package store

import (
	"testing"
	"time"
)

func TestStartTimeIsKeptInUTC(t *testing.T) {
	f := newFixture(t)
	columns := []ColumnInput{{Title: "a"}, {Title: "b"}}
	r, err := f.s.CreateRetro(f.ctx, f.priya, NewRetro{Title: "Sprint 42", Columns: columns, StartsAt: "2027-01-14T18:30:00-08:00"})
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2027, 1, 15, 2, 30, 0, 0, time.UTC)
	var stored string
	if err := f.s.db.QueryRow(`SELECT starts_at FROM retros WHERE id = ?`, r.ID).Scan(&stored); err != nil || stored != "2027-01-15T02:30:00Z" {
		t.Fatalf("stored %q, %v", stored, err)
	}
	if got, _ := f.s.Retro(f.ctx, r.ID); got.StartsAt == nil || !got.StartsAt.Equal(want) {
		t.Fatalf("starts = %v", got.StartsAt)
	}

	if err := f.s.UpdateRetro(f.ctx, r.ID, RetroSettings{Title: "Sprint 42", MaxVotes: 5, StartsAt: "next Tuesday"}); !isProblem(err) {
		t.Fatalf("nonsense start: %v", err)
	}
	if err := f.s.UpdateRetro(f.ctx, r.ID, RetroSettings{Title: "Sprint 42", MaxVotes: 5}); err != nil {
		t.Fatal(err)
	}
	if got, _ := f.s.Retro(f.ctx, r.ID); got.StartsAt != nil {
		t.Fatalf("starts after clearing = %v", got.StartsAt)
	}
}

func TestStartTimeHoldsNobodyBack(t *testing.T) {
	f := newFixture(t)
	r, _ := f.s.CreateRetro(f.ctx, f.priya, NewRetro{Title: "Sprint 42", Columns: []ColumnInput{{Title: "a"}, {Title: "b"}}, StartsAt: stamp(time.Now().Add(72 * time.Hour))})
	if _, err := f.s.AddNote(f.ctx, r.ID, f.sam, r.Columns[0].ID, "Written early"); err != nil {
		t.Fatal(err)
	}
	if err := f.s.SetStage(f.ctx, r.ID, Group); err != nil {
		t.Fatal(err)
	}
}
