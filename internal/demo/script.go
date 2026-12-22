package demo

import (
	"slices"
	"time"

	"github.com/ellgreen/thoughts/internal/store"
)

var mates = []string{"Priya", "Sam", "Jo"}

const (
	priya = iota
	sam
	jo
)

var retro = store.NewRetro{
	Title: "Sprint 41",
	Columns: []store.ColumnInput{
		{Title: "Went well", Description: "What should we keep doing?"},
		{Title: "Puzzled us", Description: "What didn't make sense?"},
		{Title: "Try next", Description: "One thing to change next sprint"},
	},
}

type line struct {
	who     int
	column  int
	content string
}

const (
	pairing    = "Pairing on the billing migration meant nobody was stuck on their own"
	checkout   = "The checkout test failed nine times and passed on retry"
	alerts     = "Who owns the alerts channel now?"
	friday     = "Shipped on a Friday and nothing broke"
	muted      = "I muted the alerts channel because it never stops"
	rerunning  = "Two days lost to re-running CI"
	pairMore   = "Pair on every risky change, not just migrations"
	quarantine = "Quarantine tests that fail and pass on retry"
)

var lines = []line{
	{priya, 0, pairing},
	{sam, 1, checkout},
	{jo, 1, muted},
	{sam, 0, friday},
	{priya, 1, alerts},
	{jo, 2, quarantine},
	{sam, 1, rerunning},
	{priya, 2, pairMore},
}

var moves = []struct {
	who        int
	note, onto string
}{
	{sam, rerunning, checkout},
	{jo, quarantine, checkout},
	{priya, muted, alerts},
	{jo, pairMore, pairing},
}

var names = []struct {
	who         int
	note, title string
}{
	{sam, checkout, "Flaky CI"},
	{priya, alerts, "Who owns alerts"},
	{jo, pairing, "Pairing"},
}

// theirs stands for whatever the visitor wrote first.
const theirs = "\x00theirs"

var votes = [][]string{
	priya: {checkout, theirs, checkout, alerts},
	sam:   {checkout, pairing, checkout, theirs},
	jo:    {alerts, checkout, alerts, pairing},
}

var reactions = []struct {
	who         int
	note, emoji string
}{
	{jo, theirs, "🎉"},
	{sam, friday, "😂"},
	{priya, theirs, "👀"},
	{jo, friday, "🎉"},
	{sam, muted, "😮"},
}

var moods = []int{priya: 4, sam: 3, jo: 4}

const (
	revealAfter = 24 * time.Second
	// A visitor who has started writing gets longer before a teammate moves
	// everyone on.
	revealAfterWriting = 45 * time.Second
)

// act is one thing a simulated person does. Its key is what stops them doing
// it twice when the visitor undoes it.
type act struct {
	key  string
	who  store.User
	name string
	args map[string]any
}

type scene struct {
	b       store.Board
	mates   []store.User
	visitor string
	done    map[string]bool
}

func (s scene) note(content string) (store.Note, bool) {
	i := slices.IndexFunc(s.b.Notes, func(n store.Note) bool {
		if content == theirs {
			return n.AuthorID == s.visitor
		}
		return n.AuthorID != s.visitor && n.Content == content
	})
	if i < 0 {
		return store.Note{}, false
	}
	return s.b.Notes[i], true
}

func (s scene) sizeOf(groupID string) int {
	n := 0
	for _, x := range s.b.Notes {
		if x.GroupID == groupID {
			n++
		}
	}
	return n
}

func (s scene) ready(id string) bool { return slices.Contains(s.b.Ready, id) }

func (s scene) allReady() bool {
	return !slices.ContainsFunc(s.mates, func(u store.User) bool { return !s.ready(u.ID) })
}

// next is the first thing on the script that hasn't happened yet, judged
// from the board alone, so it picks up where it left off after a reconnect.
func (s scene) next() (act, bool) {
	var acts []act
	switch s.b.Retro.Stage {
	case store.Reflect:
		acts = s.writing()
	case store.Group:
		acts = s.grouping()
	case store.Vote:
		acts = s.voting()
	case store.Discuss:
		acts = s.discussing()
	}
	for _, a := range acts {
		if !s.done[a.key] {
			return a, true
		}
	}
	return act{}, false
}

func (s scene) writing() []act {
	var out []act
	left := make([]int, len(s.mates))
	for _, l := range lines {
		left[l.who]++
	}
	for _, l := range lines {
		who := s.mates[l.who]
		if _, ok := s.note(l.content); !ok {
			column := s.b.Retro.Columns[min(l.column, len(s.b.Retro.Columns)-1)]
			out = append(out, act{"write " + l.content, who, "note.add", map[string]any{"columnId": column.ID, "content": l.content}})
		}
		if left[l.who]--; left[l.who] == 0 {
			out = append(out, s.finish(l.who)...)
		}
	}
	return out
}

func (s scene) finish(who int) []act {
	u := s.mates[who]
	if s.ready(u.ID) {
		return nil
	}
	var out []act
	if s.b.Retro.Stage == store.Reflect && !slices.ContainsFunc(s.b.Moods, func(m store.MoodRow) bool { return m.UserID == u.ID }) {
		out = append(out, act{"mood " + u.Name, u, "mood.set", map[string]any{"mood": moods[who]}})
	}
	return append(out, act{"ready " + string(s.b.Retro.Stage) + " " + u.Name, u, "ready.set", map[string]any{"ready": true}})
}

func (s scene) everyoneFinish() []act {
	var out []act
	for i := range s.mates {
		out = append(out, s.finish(i)...)
	}
	return out
}

func (s scene) grouping() []act {
	if s.allReady() {
		return nil
	}
	var out []act
	for _, m := range moves {
		note, ok := s.note(m.note)
		onto, there := s.note(m.onto)
		if ok && there && note.GroupID != onto.GroupID && s.sizeOf(note.GroupID) == 1 {
			out = append(out, act{"move " + m.note, s.mates[m.who], "note.move", map[string]any{"id": note.ID, "groupId": onto.GroupID}})
		}
	}
	for _, n := range names {
		note, ok := s.note(n.note)
		if !ok || s.sizeOf(note.GroupID) < 2 {
			continue
		}
		if g := slices.IndexFunc(s.b.Groups, func(g store.GroupRow) bool { return g.ID == note.GroupID }); g >= 0 && s.b.Groups[g].Title == "" {
			out = append(out, act{"name " + n.title, s.mates[n.who], "group.name", map[string]any{"id": note.GroupID, "title": n.title}})
		}
	}
	return append(out, s.everyoneFinish()...)
}

func (s scene) voting() []act {
	var out []act
	for round := range len(votes[0]) {
		for who, plan := range votes {
			u := s.mates[who]
			used := 0
			for _, v := range s.b.Votes {
				if v.UserID == u.ID {
					used += v.Count
				}
			}
			if used > round || round >= s.b.Retro.MaxVotes {
				continue
			}
			note, ok := s.note(plan[round])
			if !ok {
				note, ok = s.note(friday)
			}
			if ok {
				out = append(out, act{"vote " + u.Name + string(rune('0'+round)), u, "vote.cast", map[string]any{"groupId": note.GroupID, "delta": 1}})
			}
		}
	}
	return append(out, s.everyoneFinish()...)
}

func (s scene) discussing() []act {
	var out []act
	for _, r := range reactions {
		note, ok := s.note(r.note)
		u := s.mates[r.who]
		if ok && !slices.Contains(s.b.Reactions, store.Reaction{NoteID: note.ID, UserID: u.ID, Emoji: r.emoji}) {
			out = append(out, act{"react " + u.Name + r.note, u, "reaction.set", map[string]any{"noteId": note.ID, "emoji": r.emoji, "on": true}})
		}
	}
	if len(s.b.Actions) == 0 {
		due := time.Now().AddDate(0, 0, 7).Format(time.DateOnly)
		out = append(out, act{"action", s.mates[jo], "action.add", map[string]any{"what": quarantine, "who": "Jo", "dueOn": due}})
	}
	return out
}

// reveal is when a teammate moves everyone on from reflecting, counted from
// the visitor's arrival, so someone only watching still sees it.
func (s scene) reveal() (act, time.Duration, bool) {
	const key = "reveal"
	grouped := slices.ContainsFunc(s.b.Groups, func(g store.GroupRow) bool { return g.Title != "" || s.sizeOf(g.ID) > 1 })
	if s.done[key] || grouped || s.b.Retro.Stage != store.Reflect || !s.allReady() {
		return act{}, 0, false
	}
	after := revealAfter
	if _, wrote := s.note(theirs); wrote {
		after = revealAfterWriting
	}
	if s.ready(s.visitor) {
		after = 0
	}
	return act{key, s.mates[sam], "stage.set", map[string]any{"stage": store.Group}}, after, true
}
