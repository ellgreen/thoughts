// Package demo runs thoughts as a public try-it-out: each visitor gets a
// private sample retro with simulated teammates, deleted about an hour later.
package demo

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/ellgreen/thoughts/internal/store"
)

const (
	Lifetime = time.Hour
	// Someone still in their retro keeps it past Lifetime, but not for ever:
	// a forgotten tab would hold its place.
	hardLimit = 3 * time.Hour
	// When every place is taken, demos nobody is in give theirs up early.
	abandonedAfter = 5 * time.Minute
	cleanEvery     = time.Minute

	maxDemos       = 200
	maxConnections = 6
	// maxCommands bounds what one visitor can store.
	maxCommands = 1500
)

var ErrBusy = errors.New("too many demos")

const (
	tooMany   = store.Problem("You've started a few demos already. Wait a minute and try again.")
	allTaken  = store.Problem("Every demo is in use right now. Try again in a few minutes.")
	tooFast   = store.Problem("That's faster than the demo can keep up with. Give it a second.")
	usedUp    = store.Problem("This demo has had all the changes it can take. Sign out and start another.")
	noImages  = store.Problem("Images are off in the demo. They work in your own copy.")
	notInDemo = store.Problem("That's off in the demo. It works in your own copy.")
)

type Options struct {
	// Proxies is how many reverse proxies are in front, for reading
	// X-Forwarded-For.
	Proxies int
	// Pace scales how long simulated people take. 1 is a human pace.
	Pace float64
	Now  func() time.Time
}

type Demo struct {
	store    *store.Store
	open     func(retroID string, mates []store.User) (Room, error)
	opts     Options
	starts   *limiter
	commands *limiter
	starting sync.Mutex
	mu       sync.Mutex
	rooms    map[string]*presence
	spent    map[string]int
}

type presence struct {
	connections int
	stop        func()
}

func New(s *store.Store, open func(retroID string, mates []store.User) (Room, error), opts Options) *Demo {
	if opts.Now == nil {
		opts.Now = time.Now
	}
	return &Demo{
		store: s, open: open, opts: opts,
		starts:   newLimiter(5, time.Minute, opts.Now),
		commands: newLimiter(30, 150*time.Millisecond, opts.Now),
		rooms:    map[string]*presence{},
		spent:    map[string]int{},
	}
}

// Start makes a demo for whoever sent r. Errors that wrap ErrBusy are limits.
func (d *Demo) Start(ctx context.Context, r *http.Request) (store.Demo, error) {
	if !d.starts.allow(clientKey(r, d.opts.Proxies)) {
		return store.Demo{}, errors.Join(ErrBusy, tooMany)
	}
	d.starting.Lock()
	defer d.starting.Unlock()
	running, err := d.store.Demos(ctx)
	if err != nil {
		return store.Demo{}, err
	}
	if len(running) >= maxDemos {
		freed, err := d.clear(ctx, running, abandonedAfter)
		if err != nil {
			return store.Demo{}, err
		}
		if freed == 0 {
			return store.Demo{}, errors.Join(ErrBusy, allTaken)
		}
	}
	return d.store.StartDemo(ctx, "Guest", mates, retro)
}

// Enter counts a connection to the visitor's retro. Simulated people are
// there from the first connection to the last; leave waits for them to go.
func (d *Demo) Enter(ctx context.Context, v store.Demo) (leave func(), err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	p, ok := d.rooms[v.RetroID]
	if !ok {
		room, err := d.open(v.RetroID, v.Mates)
		if err != nil {
			return nil, err
		}
		ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
		stopped := make(chan struct{})
		go func() {
			defer close(stopped)
			defer room.Close()
			play(ctx, room, v, d.opts.Pace)
			<-ctx.Done()
		}()
		p = &presence{stop: func() { cancel(); <-stopped }}
		d.rooms[v.RetroID] = p
	}
	if p.connections >= maxConnections {
		return nil, errors.Join(ErrBusy, store.Problem("This demo is open in too many tabs. Close one and try again."))
	}
	p.connections++
	return sync.OnceFunc(func() {
		d.mu.Lock()
		p.connections--
		last := p.connections == 0
		if last {
			delete(d.rooms, v.RetroID)
		}
		d.mu.Unlock()
		if last {
			p.stop()
		}
	}), nil
}

var allowed = map[string]bool{
	"retro.update": true, "stage.set": true, "ready.set": true, "spotlight.set": true, "mood.set": true,
	"timer.start": true, "timer.add": true, "timer.pause": true, "timer.resume": true, "timer.clear": true,
	"column.add": true, "column.update": true, "column.delete": true,
	"note.add": true, "note.edit": true, "note.delete": true, "note.move": true,
	"group.name": true, "vote.cast": true, "reaction.set": true,
	"action.add": true, "action.update": true, "action.done": true, "action.delete": true,
}

// Allow says whether a command may run. A nil Demo allows everything.
func (d *Demo) Allow(retroID, name string, args json.RawMessage) error {
	if d == nil {
		return nil
	}
	if !allowed[name] {
		return notInDemo
	}
	if name == "note.edit" {
		var a struct {
			ImgURL *string `json:"imgUrl"`
		}
		if json.Unmarshal(args, &a) == nil && a.ImgURL != nil && *a.ImgURL != "" {
			return noImages
		}
	}
	if !d.commands.allow(retroID) {
		return tooFast
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.spent[retroID] >= maxCommands {
		return usedUp
	}
	d.spent[retroID]++
	return nil
}

func (d *Demo) Clean(ctx context.Context) {
	tick := time.NewTicker(cleanEvery)
	defer tick.Stop()
	for {
		if err := d.cleanOnce(ctx); err != nil && ctx.Err() == nil {
			slog.ErrorContext(ctx, "clearing old demos", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (d *Demo) cleanOnce(ctx context.Context) error {
	d.starts.prune()
	d.commands.prune()
	running, err := d.store.Demos(ctx)
	if err != nil {
		return err
	}
	_, err = d.clear(ctx, running, Lifetime)
	return err
}

func (d *Demo) clear(ctx context.Context, running []store.DemoAge, age time.Duration) (int, error) {
	n := 0
	for _, x := range running {
		old := d.opts.Now().Sub(x.StartedAt)
		if old < age || (d.occupied(x.RetroID) && old < hardLimit) {
			continue
		}
		if err := d.store.DeleteDemo(ctx, x.Token); err != nil {
			return n, err
		}
		d.mu.Lock()
		delete(d.spent, x.RetroID)
		d.mu.Unlock()
		n++
	}
	return n, nil
}

func (d *Demo) occupied(retroID string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.rooms[retroID] != nil
}
