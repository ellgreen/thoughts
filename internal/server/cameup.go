package server

import (
	"errors"
	"net/http"
	"time"

	"github.com/pressbed/thoughts/internal/store"
)

type pastActionResource struct {
	What string `json:"what"`
	// State is "done", "open", "carried" or "dropped".
	State string `json:"state"`
}

type occurrenceResource struct {
	RetroID   string               `json:"retroId"`
	Title     string               `json:"title"`
	CreatedAt string               `json:"createdAt"`
	Actions   []pastActionResource `json:"actions"`
}

func newOccurrenceResource(o store.Occurrence) occurrenceResource {
	out := occurrenceResource{RetroID: o.Retro.ID, Title: o.Retro.Title, CreatedAt: o.Retro.CreatedAt.Format(time.RFC3339), Actions: []pastActionResource{}}
	for _, a := range o.Actions {
		state := "open"
		switch {
		case a.DoneAt != nil:
			state = "done"
		case a.Closed != "":
			state = a.Closed
		}
		out.Actions = append(out.Actions, pastActionResource{What: a.What, State: state})
	}
	return out
}

func (a *app) cameUp(w http.ResponseWriter, r *http.Request, _ store.User) {
	found, err := a.store.CameUp(r.Context(), r.PathValue("id"))
	var p store.Problem
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "There's no retro at that link. Check it with whoever sent it.")
		return
	case errors.As(err, &p):
		writeError(w, http.StatusConflict, p.Error())
		return
	case err != nil:
		fail(w, r, err)
		return
	}
	groups := make(map[string][]occurrenceResource, len(found))
	for id, list := range found {
		for _, o := range list {
			groups[id] = append(groups[id], newOccurrenceResource(o))
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": groups})
}
