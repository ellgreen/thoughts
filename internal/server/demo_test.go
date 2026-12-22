package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/ellgreen/thoughts/internal/config"
	"github.com/ellgreen/thoughts/internal/db"
	"github.com/ellgreen/thoughts/internal/demo"
	"github.com/ellgreen/thoughts/internal/store"
	"github.com/ellgreen/thoughts/migrations"
)

func demoApp(t *testing.T, pace float64) *app {
	t.Helper()
	a := testApp(t)
	a.demo = demo.New(a.store, a.openDemoRoom, demo.Options{Pace: pace})
	return a
}

func start(t *testing.T, a *app, from string) (*http.Cookie, demoMeResource) {
	t.Helper()
	r := post("/api/demo", "")
	r.RemoteAddr = from + ":4000"
	rec := serve(a, r)
	if rec.Code != http.StatusCreated {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	var me demoMeResource
	if err := json.Unmarshal(rec.Body.Bytes(), &me); err != nil {
		t.Fatal(err)
	}
	return sessionFrom(t, rec), me
}

func get(a *app, path string, c *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.AddCookie(c)
	return serve(a, r)
}

func visit(t *testing.T, srv *httptest.Server, cookie *http.Cookie, retroID string) *person {
	t.Helper()
	conn, _, err := websocket.Dial(context.Background(), "ws"+strings.TrimPrefix(srv.URL, "http")+"/api/retros/"+retroID+"/socket",
		&websocket.DialOptions{HTTPHeader: http.Header{"Cookie": {cookie.String()}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.CloseNow() })
	p := &person{t: t, conn: conn, cookie: cookie}
	p.next("board")
	return p
}

func (p *person) until(what string, ok func(*boardResource) bool) {
	p.t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !ok(p.board) {
		if time.Now().After(deadline) {
			p.t.Fatalf("never saw %s; board %+v", what, p.board)
		}
		p.next("board")
	}
}

func TestDemoRoutesAreOffByDefault(t *testing.T) {
	if rec := serve(testApp(t), post("/api/demo", "")); rec.Code != http.StatusNotFound {
		t.Fatal(rec.Code)
	}
}

func TestDemoServesOnlyWhatItLists(t *testing.T) {
	a := demoApp(t, 1)
	cookie, me := start(t, a, "203.0.113.1")
	for _, r := range []*http.Request{
		post("/api/auth/name", `{"name":"Alex"}`), post("/api/retros", `{}`), post("/api/teams", `{"name":"Payments"}`), post("/api/ai/template", `{}`),
		post("/api/retros/"+me.Demo.RetroID+"/summary/link", ""),
		httptest.NewRequest(http.MethodGet, "/api/gifs?q=cat", nil), httptest.NewRequest(http.MethodGet, "/api/tags/payments", nil),
	} {
		r.AddCookie(cookie)
		if rec := serve(a, r); rec.Code != http.StatusNotFound && rec.Code != http.StatusMethodNotAllowed {
			t.Errorf("%s %s: %d", r.Method, r.URL.Path, rec.Code)
		}
	}
}

func TestDemoVisitorsCannotReachEachOther(t *testing.T) {
	a := demoApp(t, 1)
	one, mine := start(t, a, "203.0.113.1")
	_, theirs := start(t, a, "203.0.113.2")
	if rec := get(a, "/api/retros/"+mine.Demo.RetroID, one); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"unlisted":true`) {
		t.Fatalf("own retro: %d %s", rec.Code, rec.Body)
	}
	for _, suffix := range []string{"", "/socket", "/export.md", "/summary", "/came-up"} {
		if rec := get(a, "/api/retros/"+theirs.Demo.RetroID+suffix, one); rec.Code != http.StatusNotFound {
			t.Errorf("someone else's retro%s: %d", suffix, rec.Code)
		}
	}
	if rec := get(a, "/api/retros", one); strings.TrimSpace(rec.Body.String()) != `{"retros":[]}` {
		t.Errorf("list = %s", rec.Body)
	}
}

func TestDemoStartsAreRateLimited(t *testing.T) {
	a := demoApp(t, 1)
	for range 5 {
		start(t, a, "203.0.113.1")
	}
	r := post("/api/demo", "")
	r.RemoteAddr = "203.0.113.1:9"
	if rec := serve(a, r); rec.Code != http.StatusTooManyRequests {
		t.Fatalf("sixth: %d", rec.Code)
	}
	start(t, a, "203.0.113.2")
}

func TestDemoPlaysAWholeRetro(t *testing.T) {
	a := demoApp(t, 0.01)
	srv := httptest.NewServer(a.handler())
	defer srv.Close()
	cookie, me := start(t, a, "203.0.113.1")
	p := visit(t, srv, cookie, me.Demo.RetroID)

	if msg := p.do("note.add", map[string]string{"columnId": p.board.Retro.Columns[0].ID, "content": "The demo wrote itself"}); msg != "" {
		t.Fatal(msg)
	}
	hidden := 0
	for _, g := range p.board.Groups {
		for _, n := range g.Notes {
			if !n.Mine && n.Content == "" {
				hidden++
			}
		}
	}
	if len(p.board.Groups) > 1 && hidden == 0 {
		t.Fatal("simulated notes aren't hidden")
	}
	p.until("a teammate reveal the notes", func(b *boardResource) bool { return b.Retro.Stage == store.Group })
	p.until("three named groups and three people done", func(b *boardResource) bool {
		named := 0
		for _, g := range b.Groups {
			if g.Title != "" {
				named++
			}
		}
		return named == 3 && len(b.Ready) == 3
	})
	if msg := p.do("stage.set", map[string]string{"stage": "vote"}); msg != "" {
		t.Fatal(msg)
	}
	p.until("everyone vote", func(b *boardResource) bool { return len(b.Ready) == 3 })
	if msg := p.do("stage.set", map[string]string{"stage": "discuss"}); msg != "" {
		t.Fatal(msg)
	}
	p.until("reactions to the visitor's note and an action", func(b *boardResource) bool {
		for _, g := range b.Groups {
			for _, n := range g.Notes {
				if n.Mine && len(n.Reactions) == 2 {
					return len(b.Actions) == 1
				}
			}
		}
		return false
	})
	votes := 0
	for _, g := range p.board.Groups {
		if g.Votes != nil {
			votes += *g.Votes
		}
	}
	if votes != 12 {
		t.Fatalf("%d votes", votes)
	}
	if p.board.Mood.Count < 3 {
		t.Fatal("no average mood from the teammates' check-ins")
	}
	if rec := get(a, "/api/retros/"+me.Demo.RetroID+"/summary", cookie); rec.Code != http.StatusOK {
		t.Fatalf("summary: %d %s", rec.Code, rec.Body)
	}
	if err := a.store.Check(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestDemoRefusesImagesAndUnlistedCommands(t *testing.T) {
	a := demoApp(t, 100)
	srv := httptest.NewServer(a.handler())
	defer srv.Close()
	cookie, me := start(t, a, "203.0.113.1")
	p := visit(t, srv, cookie, me.Demo.RetroID)
	p.do("note.add", map[string]string{"columnId": p.board.Retro.Columns[0].ID, "content": "Mine"})
	id := p.board.Groups[0].Notes[0].ID
	if msg := p.do("note.edit", map[string]string{"id": id, "imgUrl": "https://example.com/a.gif"}); !strings.Contains(msg, "Images are off") {
		t.Fatalf("image: %q", msg)
	}
	for _, name := range []string{"ai.dismiss", "ai.suggest", "ai.apply", "actions.post"} {
		if msg := p.do(name, map[string]string{"id": "x"}); !strings.Contains(msg, "off in the demo") {
			t.Fatalf("%s: %q", name, msg)
		}
	}
}

func TestAFastVisitorIsSlowedButTeammatesAreNot(t *testing.T) {
	a := demoApp(t, 0.01)
	srv := httptest.NewServer(a.handler())
	defer srv.Close()
	cookie, me := start(t, a, "203.0.113.1")
	p := visit(t, srv, cookie, me.Demo.RetroID)
	slowed := false
	for i := 0; i < 200 && !slowed; i++ {
		slowed = strings.Contains(p.do("timer.clear", map[string]any{}), "faster than the demo")
	}
	if !slowed {
		t.Fatal("never slowed")
	}
	p.until("teammates carry on", func(b *boardResource) bool { return b.Retro.Stage == store.Group && len(b.Ready) == 3 })
}

func TestDemoPeopleLeaveWithTheVisitor(t *testing.T) {
	a := demoApp(t, 0.01)
	srv := httptest.NewServer(a.handler())
	defer srv.Close()
	cookie, me := start(t, a, "203.0.113.1")
	p := visit(t, srv, cookie, me.Demo.RetroID)
	p.next("presence")
	_ = p.conn.CloseNow()
	for deadline := time.Now().Add(5 * time.Second); a.hubs.Len() > 0; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the room stayed open")
		}
	}
	before, _ := a.store.Board(context.Background(), me.Demo.RetroID)
	time.Sleep(200 * time.Millisecond)
	after, _ := a.store.Board(context.Background(), me.Demo.RetroID)
	if len(before.Notes) != len(after.Notes) || len(before.Ready) != len(after.Ready) {
		t.Fatal("simulated people carried on in an empty room")
	}
}

func TestDemoWillNotStartOnAV1Database(t *testing.T) {
	for _, version := range []string{"0.3.0", "1.2.1"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "thoughts.sqlite")
		b, err := os.ReadFile(filepath.Join("..", "v1import", "testdata", version, "thoughts.sqlite"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0o600); err != nil {
			t.Fatal(err)
		}
		cfg := config.Config{Address: "localhost:0", DataPath: dir, DatabaseFile: "thoughts.sqlite", SessionKeyFile: "session.key", Auth: []string{"name"}, Demo: true, ShutdownTimeout: time.Second}
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := Run(ctx, cfg, "test"); err == nil || !strings.Contains(err.Error(), "THOUGHTS_DEMO") {
			t.Fatalf("%s: Run = %v", version, err)
		}
		d, err := db.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		if v1, err := db.IsV1(context.Background(), d); err != nil || !v1 {
			t.Fatalf("%s was converted: %v", version, err)
		}
		_ = d.Close()
	}
}

func TestDemoWillNotStartOnARealDatabase(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Config{Address: "localhost:0", DataPath: dir, DatabaseFile: "thoughts.sqlite", SessionKeyFile: "session.key", Auth: []string{"name"}, Demo: true, ShutdownTimeout: time.Second}
	d, err := db.Open(filepath.Join(dir, "thoughts.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := db.Migrate(ctx, d, migrations.FS); err != nil {
		t.Fatal(err)
	}
	s := store.New(d)
	u, _ := s.SignIn(ctx, store.Identity{Provider: "name", Name: "Alex"})
	if _, err := s.CreateRetro(ctx, u.ID, store.NewRetro{Title: "Real", Columns: []store.ColumnInput{{Title: "A"}, {Title: "B"}}}); err != nil {
		t.Fatal(err)
	}
	_ = d.Close()

	short, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := Run(short, cfg, "test"); err == nil || !strings.Contains(err.Error(), "THOUGHTS_DEMO") {
		t.Fatalf("Run = %v", err)
	}
	d, _ = db.Open(filepath.Join(dir, "thoughts.sqlite"))
	defer d.Close()
	if list, err := store.New(d).ListRetros(ctx, "", 10); err != nil || len(list) != 1 {
		t.Fatalf("retros after = %v, %v", list, err)
	}
}
