package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

const demoProvider = "demo"

// Demo is one visitor's sample retro and its cast. The retro is created by
// Mates[0], who can never have a session, so a retro a real person makes is
// never mistaken for one that may be deleted.
type Demo struct {
	Token     string
	RetroID   string
	Visitor   User
	Mates     []User
	StartedAt time.Time
}

func demoSubject(role, token string) string { return role + ":" + token }

func (s *Store) StartDemo(ctx context.Context, visitor string, mates []string, in NewRetro) (Demo, error) {
	d := Demo{Token: rand.Text()}
	var err error
	if d.Visitor, err = s.SignIn(ctx, Identity{Provider: demoProvider, Subject: demoSubject("visitor", d.Token), Name: visitor}); err != nil {
		return d, err
	}
	d.StartedAt = d.Visitor.CreatedAt
	for i, name := range mates {
		role := "host"
		if i > 0 {
			role = fmt.Sprintf("mate%d", i)
		}
		u, err := s.SignIn(ctx, Identity{Provider: demoProvider, Subject: demoSubject(role, d.Token), Name: name})
		if err != nil {
			return d, err
		}
		d.Mates = append(d.Mates, u)
	}
	in.Unlisted = true
	r, err := s.CreateRetro(ctx, d.Mates[0].ID, in)
	d.RetroID = r.ID
	return d, err
}

// DemoFor is the demo this visitor started, or ErrNotFound once it's gone.
func (s *Store) DemoFor(ctx context.Context, visitorID string) (Demo, error) {
	var subject string
	err := s.db.QueryRowContext(ctx, `SELECT subject FROM identities WHERE provider = ? AND user_id = ?`, demoProvider, visitorID).Scan(&subject)
	if errors.Is(err, sql.ErrNoRows) {
		return Demo{}, ErrNotFound
	}
	if err != nil {
		return Demo{}, err
	}
	token, ok := strings.CutPrefix(subject, "visitor:")
	if !ok {
		return Demo{}, ErrNotFound
	}
	d := Demo{Token: token}
	var people []User
	if err := scanAll(ctx, s.db, &people, `SELECT u.id, u.name, u.created_at FROM identities i JOIN users u ON u.id = i.user_id
		WHERE i.provider = ? AND i.subject LIKE '%:' || ? ORDER BY i.subject`, []any{demoProvider, token},
		func(r *sql.Rows, u *User) error {
			var created string
			if err := r.Scan(&u.ID, &u.Name, &created); err != nil {
				return err
			}
			var err error
			u.CreatedAt, err = parseStamp(created)
			return err
		}); err != nil {
		return d, err
	}
	for _, u := range people {
		if u.ID == visitorID {
			d.Visitor, d.StartedAt = u, u.CreatedAt
		} else {
			d.Mates = append(d.Mates, u)
		}
	}
	if len(d.Mates) == 0 {
		return d, ErrNotFound
	}
	err = s.db.QueryRowContext(ctx, `SELECT id FROM retros WHERE created_by = ?`, d.Mates[0].ID).Scan(&d.RetroID)
	if errors.Is(err, sql.ErrNoRows) {
		return d, ErrNotFound
	}
	return d, err
}

type DemoAge struct {
	Token     string
	RetroID   string
	StartedAt time.Time
}

// Demos is every demo, oldest first, including any that failed part way
// through being made and have no retro.
func (s *Store) Demos(ctx context.Context) ([]DemoAge, error) {
	var out []DemoAge
	err := scanAll(ctx, s.db, &out, `SELECT substr(v.subject, 9), COALESCE(r.id, ''), v.created_at FROM identities v
		LEFT JOIN identities h ON h.provider = v.provider AND h.subject = 'host:' || substr(v.subject, 9)
		LEFT JOIN retros r ON r.created_by = h.user_id
		WHERE v.provider = ? AND v.subject LIKE 'visitor:%' ORDER BY v.created_at, v.user_id`, []any{demoProvider},
		func(r *sql.Rows, d *DemoAge) error {
			var created string
			if err := r.Scan(&d.Token, &d.RetroID, &created); err != nil {
				return err
			}
			var err error
			d.StartedAt, err = parseStamp(created)
			return err
		})
	return out, err
}

func (s *Store) DeleteDemo(ctx context.Context, token string) error {
	return s.inTx(ctx, func(tx *sql.Tx) error {
		const cast = `SELECT user_id FROM identities WHERE provider = ? AND subject LIKE '%:' || ?`
		if _, err := tx.ExecContext(ctx, `DELETE FROM retros WHERE created_by IN (SELECT user_id FROM identities WHERE provider = ? AND subject = ?)`,
			demoProvider, demoSubject("host", token)); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `DELETE FROM users WHERE id IN (`+cast+`)`, demoProvider, token)
		return err
	})
}

// OnlyDemo returns an error naming what it found unless everything in the
// database was made by demo mode. It runs before migrations, so it must cope
// with an empty file and with a v1 database.
func (s *Store) OnlyDemo(ctx context.Context) error {
	var tables, users, ours int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*), COUNT(CASE WHEN name = 'users' THEN 1 END),
		COUNT(CASE WHEN name = 'schema_migrations' THEN 1 END) FROM sqlite_master WHERE type = 'table'`).Scan(&tables, &users, &ours); err != nil {
		return err
	}
	if tables == 0 || (tables == 1 && ours == 1) {
		return nil
	}
	if users == 0 || ours == 0 {
		return errors.New("it isn't one demo mode made")
	}
	checks := []struct{ what, query string }{
		{"people who aren't part of a demo", `SELECT COUNT(*) FROM users u WHERE NOT EXISTS (SELECT 1 FROM identities i WHERE i.user_id = u.id AND i.provider = 'demo')`},
		{"retros that aren't demos", `SELECT COUNT(*) FROM retros r WHERE NOT EXISTS (SELECT 1 FROM identities i WHERE i.user_id = r.created_by AND i.provider = 'demo' AND i.subject LIKE 'host:%')`},
		{"teams", `SELECT COUNT(*) FROM teams`},
	}
	for _, c := range checks {
		var n int
		if err := s.db.QueryRowContext(ctx, c.query).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("it holds %s (%d)", c.what, n)
		}
	}
	return nil
}
