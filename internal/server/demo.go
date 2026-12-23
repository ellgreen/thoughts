package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/pressbed/thoughts/internal/demo"
	"github.com/pressbed/thoughts/internal/live"
	"github.com/pressbed/thoughts/internal/store"
	"github.com/pressbed/thoughts/internal/web"
)

type demoResource struct {
	RetroID  string `json:"retroId"`
	ClearsAt string `json:"clearsAt"`
}

type demoMeResource struct {
	meResource
	Demo demoResource `json:"demo"`
}

func newDemoMeResource(a *app, d store.Demo) demoMeResource {
	return demoMeResource{meResource: a.meFor(d.Visitor), Demo: demoResource{RetroID: d.RetroID, ClearsAt: d.StartedAt.Add(demo.Lifetime).UTC().Format(time.RFC3339)}}
}

// demoRoutes is all a demo serves. It's a list of its own rather than the
// usual routes with some taken out, so a new route is never public in a demo
// until someone decides it should be.
func (a *app) demoRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", a.health)
	mux.HandleFunc("GET /api/auth/providers", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"providers": []providerResource{{ID: "demo", Label: "Demo", Kind: "demo"}}})
	})
	mux.HandleFunc("POST /api/auth/signout", a.signOut)
	mux.HandleFunc("POST /api/demo", a.startDemo)
	mux.Handle("GET /api/me", a.requireDemo(func(w http.ResponseWriter, _ *http.Request, d store.Demo) {
		writeJSON(w, http.StatusOK, newDemoMeResource(a, d))
	}))
	mux.Handle("GET /api/retros/{id}", a.requireDemo(ownDemo(a.getRetro)))
	mux.Handle("GET /api/retros/{id}/export.md", a.requireDemo(ownDemo(a.exportRetro)))
	mux.Handle("GET /api/retros/{id}/summary", a.requireDemo(ownDemo(a.summary)))
	mux.Handle("GET /api/retros/{id}/came-up", a.requireDemo(ownDemo(func(w http.ResponseWriter, _ *http.Request, _ store.User) {
		writeJSON(w, http.StatusOK, map[string]any{"groups": map[string]any{}})
	})))
	mux.Handle("GET /api/retros/{id}/socket", a.requireDemo(a.demoSocket))
	for _, list := range []string{"retros", "tags", "teams"} {
		mux.Handle("GET /api/"+list, a.requireDemo(func(w http.ResponseWriter, _ *http.Request, _ store.Demo) {
			writeJSON(w, http.StatusOK, map[string]any{list: []any{}})
		}))
	}
	mux.Handle("/api/", http.NotFoundHandler())
	mux.Handle("/", web.Handler(a.page))
	return mux
}

func (a *app) requireDemo(next func(http.ResponseWriter, *http.Request, store.Demo)) http.Handler {
	return a.requireUser(func(w http.ResponseWriter, r *http.Request, u store.User) {
		d, err := a.store.DemoFor(r.Context(), u.ID)
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusUnauthorized, "That demo has been cleared. Start another.")
			return
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		next(w, r, d)
	})
}

func ownDemo(next func(http.ResponseWriter, *http.Request, store.User)) func(http.ResponseWriter, *http.Request, store.Demo) {
	return func(w http.ResponseWriter, r *http.Request, d store.Demo) {
		if r.PathValue("id") != d.RetroID {
			writeError(w, http.StatusNotFound, "There's no retro at that link.")
			return
		}
		next(w, r, d.Visitor)
	}
}

func (a *app) startDemo(w http.ResponseWriter, r *http.Request) {
	d, err := a.demo.Start(r.Context(), r)
	if writeBusy(w, err) {
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	token, err := a.store.CreateSession(r.Context(), d.Visitor.ID)
	if err != nil {
		fail(w, r, err)
		return
	}
	http.SetCookie(w, a.cookie(r, sessionCookie, token, store.SessionLifetime))
	writeJSON(w, http.StatusCreated, newDemoMeResource(a, d))
}

func writeBusy(w http.ResponseWriter, err error) bool {
	var p store.Problem
	if !errors.Is(err, demo.ErrBusy) || !errors.As(err, &p) {
		return false
	}
	writeError(w, http.StatusTooManyRequests, p.Error())
	return true
}

func (a *app) demoSocket(w http.ResponseWriter, r *http.Request, d store.Demo) {
	a.sockets.Add(1)
	defer a.sockets.Done()
	ownDemo(func(w http.ResponseWriter, r *http.Request, u store.User) {
		leave, err := a.demo.Enter(r.Context(), d)
		if writeBusy(w, err) {
			return
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		defer leave()
		a.socket(w, r, u)
	})(w, r, d)
}

// demoRoom puts simulated people in a retro's hub like anyone connected.
type demoRoom struct {
	app     *app
	retroID string
	hub     *live.Hub
	changed chan struct{}
	stop    chan struct{}
	release func()
	clients []*live.Client
}

func (a *app) openDemoRoom(retroID string, mates []store.User) (demo.Room, error) {
	hub, release := a.hubs.Acquire(retroID)
	r := &demoRoom{app: a, retroID: retroID, hub: hub, changed: make(chan struct{}, 1), stop: make(chan struct{}), release: release}
	for _, u := range mates {
		c := live.NewClient(live.Person{ID: u.ID, Name: u.Name})
		if err := hub.Join(c, func(v int64) (live.Render, error) { return a.boardRender(context.Background(), retroID, v) }); err != nil {
			r.Close()
			return nil, err
		}
		r.clients = append(r.clients, c)
		go r.listen(c)
	}
	return r, nil
}

func (r *demoRoom) listen(c *live.Client) {
	for {
		select {
		case <-r.stop:
			return
		case <-c.Send:
			select {
			case r.changed <- struct{}{}:
			default:
			}
		}
	}
}

func (r *demoRoom) Changed() <-chan struct{} { return r.changed }

func (r *demoRoom) Board(ctx context.Context) (store.Board, error) {
	return r.app.store.Board(ctx, r.retroID)
}

func (r *demoRoom) Do(ctx context.Context, who store.User, name string, args any) error {
	raw, err := json.Marshal(args)
	if err != nil {
		return err
	}
	var f frame
	if err := json.Unmarshal(r.app.run(ctx, r.hub, r.retroID, who, inbound{Name: name, Args: raw}), &f); err != nil {
		return err
	}
	if f.Type == "error" {
		return errors.New(f.Message)
	}
	return nil
}

func (r *demoRoom) Close() {
	for _, c := range r.clients {
		r.hub.Leave(c)
	}
	close(r.stop)
	r.release()
}
