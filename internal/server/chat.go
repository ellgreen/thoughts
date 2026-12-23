package server

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/pressbed/thoughts/internal/chat"
	"github.com/pressbed/thoughts/internal/live"
	"github.com/pressbed/thoughts/internal/store"
)

const (
	remindCheck = 5 * time.Minute
	remindHour  = 9
)

type teamChatResource struct {
	Kind string `json:"kind"`
}

type boardChatResource struct {
	Kind     string `json:"kind"`
	PostedAt string `json:"postedAt,omitempty"`
}

func (a *app) teamChat(ctx context.Context, teamID string) (*teamChatResource, error) {
	kind, _, err := a.store.TeamWebhook(ctx, teamID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &teamChatResource{Kind: kind}, nil
}

// withTeam finds the team in the path for a handler that changes it.
func (a *app) withTeam(next func(http.ResponseWriter, *http.Request, store.Team)) func(http.ResponseWriter, *http.Request, store.User) {
	return func(w http.ResponseWriter, r *http.Request, _ store.User) {
		t, err := a.store.TeamBySlug(r.Context(), r.PathValue("slug"))
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "There's no team at that link.")
			return
		}
		if err != nil {
			fail(w, r, err)
			return
		}
		next(w, r, t)
	}
}

func (a *app) setTeamChat(w http.ResponseWriter, r *http.Request, t store.Team) {
	var in struct {
		URL string `json:"url"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	webhook := strings.TrimSpace(in.URL)
	kind, err := a.chat.Kind(webhook)
	if errors.Is(err, chat.ErrConnector) {
		writeError(w, http.StatusBadRequest, "That's from an old Teams connector, which Microsoft has replaced. Make a webhook in the Workflows app instead.")
		return
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "That isn't a Slack or Teams webhook. Copy the whole address, starting with https://.")
		return
	}
	if err := a.store.SetTeamWebhook(r.Context(), t.ID, string(kind), webhook); err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, teamChatResource{Kind: string(kind)})
}

func (a *app) removeTeamChat(w http.ResponseWriter, r *http.Request, t store.Team) {
	if err := a.store.RemoveTeamWebhook(r.Context(), t.ID); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *app) testTeamChat(w http.ResponseWriter, r *http.Request, t store.Team) {
	m := chat.Message{Title: "This is a test from thoughts", Intro: "Retro actions for " + t.Name + " can be posted here."}
	a.link(&m, "Open "+t.Name, "/t/"+t.Slug)
	err := a.post(r.Context(), t.ID, m)
	if writeProblem(w, err) {
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *app) link(m *chat.Message, text, path string) {
	if a.publicURL != "" {
		m.LinkText, m.LinkURL = text, a.publicURL+path
	}
}

// post sends to a team's webhook, turning what can go wrong into something
// the person who pressed the button can act on.
func (a *app) post(ctx context.Context, teamID string, m chat.Message) error {
	kind, webhook, err := a.store.TeamWebhook(ctx, teamID)
	if errors.Is(err, store.ErrNotFound) {
		return store.Problem("This team isn't connected to Slack or Teams any more.")
	}
	if err != nil {
		return err
	}
	name := chat.Kind(kind).Name()
	err = a.chat.Post(ctx, webhook, m)
	if err == nil {
		return nil
	}
	slog.WarnContext(ctx, "chat post failed", "team", teamID, "kind", kind, "err", err)
	var status chat.StatusError
	switch {
	case errors.Is(err, chat.ErrNotAWebhook) || errors.Is(err, chat.ErrConnector):
		return store.Problem("This install doesn't post to that webhook's address any more. Connect the team again.")
	case errors.As(err, &status) && status.Gone():
		return store.Problem(name + " says that webhook doesn't work any more. Make a new one and connect it on the team's page.")
	case errors.As(err, &status):
		return store.Problem(name + " wouldn't take the message. Try again in a moment.")
	}
	return store.Problem("Couldn't get an answer from " + name + ". Check the channel before you try again.")
}

// postActions sends outside the hub's lock, so the room carries on while the
// webhook answers.
func (a *app) postActions(ctx context.Context, hub *live.Hub, retroID string, raw json.RawMessage) error {
	in, err := args[struct {
		PostedAt string `json:"postedAt"`
	}](raw)
	if err != nil {
		return err
	}
	// Someone closing their tab mid-post shouldn't leave it half sent.
	ctx = context.WithoutCancel(ctx)
	b, err := a.store.Board(ctx, retroID)
	if err != nil {
		return err
	}
	if b.Retro.Stage != store.Discuss {
		return store.Problem("Actions can be posted while you're discussing.")
	}
	if b.Chat == nil {
		return store.Problem("This team isn't connected to Slack or Teams any more.")
	}
	m := chat.Message{Title: "What we'll do after " + b.Retro.Title}
	for _, x := range b.Actions {
		if x.DoneAt == nil && x.Closed == "" {
			m.Items = append(m.Items, chat.Item{What: x.What, Detail: whoAndWhen(x)})
		}
	}
	if len(m.Items) == 0 {
		return store.Problem("There are no open actions to post.")
	}
	a.link(&m, "Open the retro", "/retros/"+retroID)

	undo, err := a.store.ClaimActionsPost(ctx, retroID, in.PostedAt)
	if err != nil {
		return err
	}
	if err := a.post(ctx, b.Team.ID, m); err != nil {
		return cmp.Or(undo(ctx), err)
	}
	return hub.Update(func(v int64) (live.Render, error) { return a.boardRender(ctx, retroID, v) })
}

func whoAndWhen(x store.Action) string {
	var parts []string
	if x.Who != "" {
		parts = append(parts, x.Who)
	}
	if due, err := time.Parse(time.DateOnly, x.DueOn); err == nil {
		parts = append(parts, "by "+due.Format("Mon 2 Jan"))
	}
	return strings.Join(parts, ", ")
}

// remindDaily runs until ctx is done. A reminder already being sent is
// finished first.
func (a *app) remindDaily(ctx context.Context) {
	tick := time.NewTicker(remindCheck)
	defer tick.Stop()
	for {
		a.remind(ctx, time.Now())
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (a *app) remind(ctx context.Context, now time.Time) {
	if now.Hour() < remindHour {
		return
	}
	day, tomorrow := now.Format(time.DateOnly), now.AddDate(0, 0, 1).Format(time.DateOnly)
	teams, err := a.store.TeamsToRemind(ctx, day, tomorrow)
	if err != nil {
		if ctx.Err() == nil {
			slog.Error("finding teams to remind", "err", err)
		}
		return
	}
	for _, t := range teams {
		if ctx.Err() != nil {
			return
		}
		if err := a.remindTeam(context.WithoutCancel(ctx), t, day, tomorrow); err != nil {
			slog.Error("reminding team", "team", t.ID, "err", err)
		}
	}
}

func (a *app) remindTeam(ctx context.Context, t store.Team, day, dueOn string) error {
	due, err := a.store.TeamActionsDue(ctx, t.ID, dueOn)
	if err != nil || len(due) == 0 {
		return err
	}
	if first, err := a.store.ClaimReminder(ctx, t.ID, day); err != nil || !first {
		return err
	}
	m := chat.Message{Title: "Due tomorrow for " + t.Name}
	for _, x := range due {
		detail := "From " + x.RetroTitle
		if x.Who != "" {
			detail = x.Who + ", from " + x.RetroTitle
		}
		m.Items = append(m.Items, chat.Item{What: x.What, Detail: detail})
	}
	a.link(&m, "Open "+t.Name, "/t/"+t.Slug)
	return a.post(ctx, t.ID, m)
}
