package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/ellgreen/thoughts/internal/db"
	"github.com/ellgreen/thoughts/migrations"
)

func demoDB(t *testing.T, migrate bool) (*sql.DB, *Store) {
	t.Helper()
	d, err := db.Open(filepath.Join(t.TempDir(), "thoughts.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if migrate {
		if err := db.Migrate(context.Background(), d, migrations.FS); err != nil {
			t.Fatal(err)
		}
	}
	return d, New(d)
}

var twoColumns = NewRetro{Title: "Sprint 41", Columns: []ColumnInput{{Title: "Went well"}, {Title: "Try next"}}}

func startDemo(t *testing.T, s *Store) Demo {
	t.Helper()
	d, err := s.StartDemo(context.Background(), "Guest", []string{"Priya", "Sam", "Jo"}, twoColumns)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestOnlyDemoAcceptsEmptyAndDemoDatabases(t *testing.T) {
	ctx := context.Background()
	for _, migrate := range []bool{false, true} {
		_, s := demoDB(t, migrate)
		if err := s.OnlyDemo(ctx); err != nil {
			t.Fatalf("empty, migrated %v: %v", migrate, err)
		}
	}
	_, s := demoDB(t, true)
	startDemo(t, s)
	if err := s.OnlyDemo(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestOnlyDemoRefusesAnythingReal(t *testing.T) {
	ctx := context.Background()
	exec := func(q string, args ...any) func(*testing.T, *sql.DB, *Store) {
		return func(t *testing.T, d *sql.DB, _ *Store) {
			if _, err := d.Exec(q, args...); err != nil {
				t.Fatal(err)
			}
		}
	}
	tests := []struct {
		name    string
		migrate bool
		setup   func(*testing.T, *sql.DB, *Store)
	}{
		{"a v1 database", false, exec(`CREATE TABLE users (id TEXT); CREATE TABLE goose_db_version (id INTEGER)`)},
		{"another program's database", false, exec(`CREATE TABLE invoices (id INTEGER)`)},
		{"someone signed in by name", true, func(t *testing.T, _ *sql.DB, s *Store) {
			if _, err := s.SignIn(ctx, Identity{Provider: "name", Name: "Alex"}); err != nil {
				t.Fatal(err)
			}
		}},
		{"a retro whose creator is gone", true, exec(`INSERT INTO retros (id, title, stage, created_at, updated_at) VALUES ('r', 'Real', 'reflect', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`)},
		{"a team", true, func(t *testing.T, _ *sql.DB, s *Store) {
			if _, err := s.CreateTeam(ctx, "Payments", ""); err != nil {
				t.Fatal(err)
			}
		}},
		{"a retro made by a demo visitor once demo mode was off", true, func(t *testing.T, _ *sql.DB, s *Store) {
			if _, err := s.CreateRetro(ctx, startDemo(t, s).Visitor.ID, twoColumns); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, s := demoDB(t, tt.migrate)
			tt.setup(t, d, s)
			if err := s.OnlyDemo(ctx); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}

func TestDeleteDemoTakesOnlyThatDemo(t *testing.T) {
	ctx := context.Background()
	d, s := demoDB(t, true)
	gone, kept := startDemo(t, s), startDemo(t, s)
	alex, _ := s.SignIn(ctx, Identity{Provider: "name", Name: "Alex"})
	realRetro, err := s.CreateRetro(ctx, alex.ID, twoColumns)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []Demo{gone, kept} {
		r, _ := s.Retro(ctx, x.RetroID)
		n, err := s.AddNote(ctx, x.RetroID, x.Mates[1].ID, r.Columns[0].ID, "Pairing worked")
		if err != nil {
			t.Fatal(err)
		}
		for _, stage := range []Stage{Group, Vote} {
			if err := s.SetStage(ctx, x.RetroID, stage); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.CastVote(ctx, x.RetroID, n.GroupID, x.Visitor.ID, 1); err != nil {
			t.Fatal(err)
		}
		if err := s.SetReady(ctx, x.RetroID, x.Visitor.ID, true); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.DeleteDemo(ctx, gone.Token); err != nil {
		t.Fatal(err)
	}
	if _, err := s.DemoFor(ctx, gone.Visitor.ID); err != ErrNotFound {
		t.Fatalf("deleted demo: %v", err)
	}
	if got, err := s.DemoFor(ctx, kept.Visitor.ID); err != nil || got.RetroID != kept.RetroID || len(got.Mates) != 3 || got.Mates[0].Name != "Priya" {
		t.Fatalf("kept demo = %+v, %v", got, err)
	}
	if _, err := s.Retro(ctx, realRetro.ID); err != nil {
		t.Fatal(err)
	}
	var users, notes int
	_ = d.QueryRow(`SELECT (SELECT COUNT(*) FROM users), (SELECT COUNT(*) FROM notes)`).Scan(&users, &notes)
	if users != 5 || notes != 1 {
		t.Fatalf("%d users and %d notes left", users, notes)
	}
	if err := s.Check(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestSimulatedPeopleHaveNoDemoOfTheirOwn(t *testing.T) {
	_, s := demoDB(t, true)
	d := startDemo(t, s)
	if _, err := s.DemoFor(context.Background(), d.Mates[0].ID); err != ErrNotFound {
		t.Fatal(err)
	}
}
