package store

import (
	"errors"
	"testing"
)

func TestSummaryLinks(t *testing.T) {
	f := newFixture(t)
	if _, err := f.s.ShareSummary(f.ctx, f.retro.ID); !isProblem(err) {
		t.Fatalf("shared while reflecting: %v", err)
	}
	if _, err := f.s.ShareSummary(f.ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("shared a retro that isn't there: %v", err)
	}
	f.stage(t, Group, Vote, Discuss)

	first, err := f.s.ShareSummary(f.ctx, f.retro.ID)
	if err != nil {
		t.Fatal(err)
	}
	if b, err := f.s.SharedBoard(f.ctx, first); err != nil || b.Retro.ID != f.retro.ID {
		t.Fatalf("shared board = %+v, %v", b.Retro, err)
	}
	var stored string
	if err := f.s.db.QueryRow(`SELECT token_hash FROM summary_links`).Scan(&stored); err != nil || stored != hash(first) {
		t.Fatalf("stored %q for %q, %v", stored, first, err)
	}

	second, err := f.s.ShareSummary(f.ctx, f.retro.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.SharedBoard(f.ctx, first); !errors.Is(err, ErrNotFound) {
		t.Fatalf("the replaced link still works: %v", err)
	}

	f.stage(t, Vote)
	if _, err := f.s.SharedBoard(f.ctx, second); !errors.Is(err, ErrNotFound) {
		t.Fatalf("shared while voting: %v", err)
	}
	f.stage(t, Discuss)
	if _, err := f.s.SharedBoard(f.ctx, second); err != nil {
		t.Fatal(err)
	}

	if err := f.s.StopSharingSummary(f.ctx, f.retro.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.SharedBoard(f.ctx, second); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a link that was turned off still works: %v", err)
	}
	if on, err := f.s.SummaryShared(f.ctx, f.retro.ID); on || err != nil {
		t.Fatalf("shared = %v, %v", on, err)
	}
}
