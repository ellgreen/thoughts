package store

import (
	"context"
	"database/sql"
	"slices"

	"github.com/pressbed/thoughts/internal/themes"
)

const earlierRetros = 50

// Occurrence is an earlier retro that had the same theme, with the actions
// from it that were about that theme.
type Occurrence struct {
	Retro   Retro
	Actions []Action
}

type pastRetro struct {
	retro  Retro
	groups []themes.Text
}

// CameUp finds, for each group in a retro, the same team's earlier retros
// with a group about the same thing, newest first. Unlisted retros are left
// out entirely.
func (s *Store) CameUp(ctx context.Context, retroID string) (map[string][]Occurrence, error) {
	r, err := s.Retro(ctx, retroID)
	if err != nil {
		return nil, err
	}
	if r.Stage != Discuss {
		return nil, Problem("Earlier retros show once you start discussing.")
	}
	out := map[string][]Occurrence{}
	if r.TeamID == "" {
		return out, nil
	}

	var past []pastRetro
	if err := scanAll(ctx, s.db, &past, `SELECT r.id, r.title, r.created_at FROM retros r
		WHERE r.team_id = ? AND r.unlisted = 0 AND r.stage = 'discuss' AND `+earlier("r")+`
		ORDER BY r.created_at DESC, r.id DESC LIMIT ?`,
		[]any{r.TeamID, stamp(r.CreatedAt), stamp(r.CreatedAt), r.ID, earlierRetros},
		func(rows *sql.Rows, p *pastRetro) error {
			var created string
			if err := rows.Scan(&p.retro.ID, &p.retro.Title, &created); err != nil {
				return err
			}
			var err error
			p.retro.CreatedAt, err = parseStamp(created)
			return err
		}); err != nil || len(past) == 0 {
		return out, err
	}

	ids, now, err := s.themesIn(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	all := [][]themes.Text{now}
	for i := range past {
		if _, past[i].groups, err = s.themesIn(ctx, past[i].retro.ID); err != nil {
			return nil, err
		}
		all = append(all, past[i].groups)
	}

	m := themes.NewMatcher(all)
	for _, p := range past {
		var actions []Action
		read := false
		for i, id := range ids {
			var matched []themes.Text
			for _, g := range p.groups {
				if m.Same(now[i], g) {
					matched = append(matched, g)
				}
			}
			if len(matched) == 0 {
				continue
			}
			if !read {
				if actions, err = actionsIn(ctx, s.db, `WHERE retro_id = ? ORDER BY created_at, id`, p.retro.ID); err != nil {
					return nil, err
				}
				read = true
			}
			about := append(matched, now[i])
			o := Occurrence{Retro: p.retro}
			for _, a := range actions {
				if slices.ContainsFunc(about, func(g themes.Text) bool { return m.About(a.What, g) }) {
					o.Actions = append(o.Actions, a)
				}
			}
			out[id] = append(out[id], o)
		}
	}
	return out, nil
}

func (s *Store) themesIn(ctx context.Context, retroID string) (ids []string, texts []themes.Text, err error) {
	type row struct{ id, title, content string }
	var rows []row
	if err := scanAll(ctx, s.db, &rows, `SELECT g.id, g.title, n.content FROM groups g JOIN notes n ON n.group_id = g.id
		WHERE g.retro_id = ? ORDER BY g.id, n.id`, []any{retroID},
		func(r *sql.Rows, v *row) error { return r.Scan(&v.id, &v.title, &v.content) }); err != nil {
		return nil, nil, err
	}
	for from := 0; from < len(rows); {
		to := from
		var notes []string
		for ; to < len(rows) && rows[to].id == rows[from].id; to++ {
			notes = append(notes, rows[to].content)
		}
		ids = append(ids, rows[from].id)
		texts = append(texts, themes.New(rows[from].title, notes...))
		from = to
	}
	return ids, texts, nil
}
