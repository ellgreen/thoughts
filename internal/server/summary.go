package server

import (
	"cmp"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/ellgreen/thoughts/internal/store"
)

const summaryTopics = 5

// publicSummaryResource is what anyone with the link can read. It must never
// hold note text, a note's author or who took part; someone named here is
// named because the room put them on an action.
type publicSummaryResource struct {
	Title  string          `json:"title"`
	Date   string          `json:"date"`
	Recap  string          `json:"recap"`
	Topics []topicResource `json:"topics"`
	// Unnamed counts the voted groups left out for having no name.
	Unnamed int                     `json:"unnamed"`
	Actions []summaryActionResource `json:"actions"`
}

type summaryResource struct {
	publicSummaryResource
	RetroID string `json:"retroId"`
	Shared  bool   `json:"shared"`
}

type topicResource struct {
	Title string `json:"title"`
	Votes int    `json:"votes"`
}

type summaryActionResource struct {
	What  string `json:"what"`
	Who   string `json:"who"`
	DueOn string `json:"dueOn"`
	Done  bool   `json:"done"`
}

func summarise(b store.Board, name func(store.GroupRow) string) publicSummaryResource {
	out := publicSummaryResource{Title: b.Retro.Title, Date: b.Retro.CreatedAt.Format(time.RFC3339), Recap: b.Retro.Recap,
		Topics: []topicResource{}, Actions: []summaryActionResource{}}
	votes := map[string]int{}
	for _, v := range b.Votes {
		votes[v.GroupID] += v.Count
	}
	voted := slices.DeleteFunc(slices.Clone(b.Groups), func(g store.GroupRow) bool { return votes[g.ID] == 0 })
	slices.SortStableFunc(voted, func(x, y store.GroupRow) int { return cmp.Compare(votes[y.ID], votes[x.ID]) })
	for _, g := range voted[:min(len(voted), summaryTopics)] {
		if title := name(g); title != "" {
			out.Topics = append(out.Topics, topicResource{Title: title, Votes: votes[g.ID]})
		} else {
			out.Unnamed++
		}
	}
	for _, a := range b.Actions {
		out.Actions = append(out.Actions, summaryActionResource{What: a.What, Who: a.Who, DueOn: a.DueOn, Done: a.DoneAt != nil})
	}
	return out
}

func publicSummary(b store.Board) publicSummaryResource {
	return summarise(b, func(g store.GroupRow) string { return g.Title })
}

// roomSummary names an untitled group by its first note, which the people in
// the room have already read.
func roomSummary(b store.Board) publicSummaryResource {
	return summarise(b, func(g store.GroupRow) string {
		if g.Title != "" {
			return g.Title
		}
		i := slices.IndexFunc(b.Notes, func(n store.Note) bool { return n.GroupID == g.ID && n.Content != "" })
		if i < 0 {
			return ""
		}
		return oneLine(b.Notes[i].Content)
	})
}

func (a *app) summary(w http.ResponseWriter, r *http.Request, _ store.User) {
	id := r.PathValue("id")
	b, err := a.store.Board(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "There's no retro at that link. Check it with whoever sent it.")
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	if b.Retro.Stage != store.Discuss {
		writeError(w, http.StatusConflict, "There's no summary yet. It's ready once the retro is being discussed.")
		return
	}
	shared, err := a.store.SummaryShared(r.Context(), id)
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, summaryResource{publicSummaryResource: roomSummary(b), RetroID: id, Shared: shared})
}

func (a *app) shareSummary(w http.ResponseWriter, r *http.Request, _ store.User) {
	token, err := a.store.ShareSummary(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "There's no retro at that link. Check it with whoever sent it.")
		return
	}
	if writeProblem(w, err) {
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"path": "/s/" + token})
}

func (a *app) stopSharingSummary(w http.ResponseWriter, r *http.Request, _ store.User) {
	if err := a.store.StopSharingSummary(r.Context(), r.PathValue("id")); err != nil {
		fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *app) sharedSummary(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Robots-Tag", "noindex")
	b, err := a.store.SharedBoard(r.Context(), r.PathValue("token"))
	if errors.Is(err, store.ErrNotFound) {
		writeError(w, http.StatusNotFound, "This link isn't on any more. Ask whoever sent it for a new one.")
		return
	}
	if err != nil {
		fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, publicSummary(b))
}
