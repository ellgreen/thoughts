package demo

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/ellgreen/thoughts/internal/db"
	"github.com/ellgreen/thoughts/internal/store"
	"github.com/ellgreen/thoughts/migrations"
)

type quietRoom struct{}

func (quietRoom) Board(context.Context) (store.Board, error) {
	return store.Board{}, store.ErrNotFound
}
func (quietRoom) Do(context.Context, store.User, string, any) error { return nil }
func (quietRoom) Changed() <-chan struct{}                          { return nil }
func (quietRoom) Close()                                            {}

func TestOldDemosGoButNotWhileSomeoneIsInThem(t *testing.T) {
	ctx := context.Background()
	d, err := db.Open(filepath.Join(t.TempDir(), "thoughts.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if err := db.Migrate(ctx, d, migrations.FS); err != nil {
		t.Fatal(err)
	}
	s := store.New(d)
	now := time.Now()
	demos := New(s, func(string, []store.User) (Room, error) { return quietRoom{}, nil }, Options{Pace: 1, Now: func() time.Time { return now }})
	empty, err := s.StartDemo(ctx, "Guest", mates, retro)
	if err != nil {
		t.Fatal(err)
	}
	busy, err := s.StartDemo(ctx, "Guest", mates, retro)
	if err != nil {
		t.Fatal(err)
	}
	leave, err := demos.Enter(ctx, busy)
	if err != nil {
		t.Fatal(err)
	}
	defer leave()

	left := func(after time.Duration) int {
		t.Helper()
		now = busy.StartedAt.Add(after)
		if err := demos.cleanOnce(ctx); err != nil {
			t.Fatal(err)
		}
		list, err := s.Demos(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}
	if n := left(59 * time.Minute); n != 2 {
		t.Fatalf("before an hour: %d", n)
	}
	if n := left(62 * time.Minute); n != 1 {
		t.Fatalf("after an hour: %d", n)
	}
	if _, err := s.DemoFor(ctx, empty.Visitor.ID); err != store.ErrNotFound {
		t.Fatal("the empty one should have gone")
	}
	if n := left(3*time.Hour + time.Minute); n != 0 {
		t.Fatalf("after three hours: %d", n)
	}
}

func TestConnectionsAreCapped(t *testing.T) {
	demos := New(nil, func(string, []store.User) (Room, error) { return quietRoom{}, nil }, Options{Pace: 1})
	v := store.Demo{RetroID: "r"}
	for range maxConnections {
		leave, err := demos.Enter(context.Background(), v)
		if err != nil {
			t.Fatal(err)
		}
		defer leave()
	}
	if _, err := demos.Enter(context.Background(), v); err == nil {
		t.Fatal("no cap")
	}
}
