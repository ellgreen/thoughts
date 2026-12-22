package demo

import (
	"context"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/ellgreen/thoughts/internal/store"
)

// Room is how simulated people take part: the same commands, through the
// same hub, as everyone else.
type Room interface {
	Board(ctx context.Context) (store.Board, error)
	Do(ctx context.Context, who store.User, name string, args any) error
	// Changed receives after any change to the board.
	Changed() <-chan struct{}
	Close()
}

func play(ctx context.Context, room Room, d store.Demo, pace float64) {
	arrived := time.Now()
	done := map[string]bool{}
	look := func() (scene, bool) {
		b, err := room.Board(ctx)
		return scene{b: b, mates: d.Mates, visitor: d.Visitor.ID, done: done}, err == nil
	}
	scaled := func(t time.Duration) time.Duration { return time.Duration(float64(t) * pace) }
	do := func(a act) {
		done[a.key] = true
		if err := room.Do(ctx, a.who, a.name, a.args); err != nil && ctx.Err() == nil {
			slog.DebugContext(ctx, "simulated person", "command", a.name, "err", err)
		}
	}

	for {
		s, ok := look()
		if !ok {
			return
		}
		if a, ok := s.next(); ok {
			if !sleep(ctx, scaled(pause(a.name, len(s.b.Notes)))) {
				return
			}
			// The visitor may have changed the board in the meantime.
			if s, ok = look(); !ok {
				return
			}
			if now, ok := s.next(); ok && now.key == a.key {
				do(now)
			}
			continue
		}
		var due <-chan time.Time
		if a, after, ok := s.reveal(); ok {
			left := scaled(after) - time.Since(arrived)
			if left <= 0 {
				if !sleep(ctx, scaled(time.Second)) {
					return
				}
				do(a)
				continue
			}
			due = time.After(left)
		}
		select {
		case <-ctx.Done():
			return
		case <-room.Changed():
		case <-due:
		}
	}
}

func pause(command string, notes int) time.Duration {
	from, spread := 1200*time.Millisecond, 1000*time.Millisecond
	switch {
	case command == "note.add" && notes < 3:
		from, spread = 400*time.Millisecond, 300*time.Millisecond
	case command == "vote.cast" || command == "mood.set":
		from, spread = 500*time.Millisecond, 700*time.Millisecond
	}
	return from + rand.N(spread)
}

func sleep(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
