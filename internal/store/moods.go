package store

import (
	"context"
	"database/sql"
	"time"
)

// MinMoods is how many people have to check in before their average is
// shown to anyone; with fewer it would give individuals away.
const MinMoods = 3

type MoodRow struct {
	UserID string
	Mood   int
}

// RetroMood is the average check-in of one retro.
type RetroMood struct {
	RetroID string
	Title   string
	At      time.Time
	Average float64
	Count   int
}

func (s *Store) SetMood(ctx context.Context, retroID, userID string, mood int) error {
	if mood < 1 || mood > 5 {
		return Problem("A mood is a number from 1 to 5.")
	}
	return s.inTx(ctx, func(tx *sql.Tx) error {
		r, err := retroIn(ctx, tx, retroID)
		if err != nil {
			return err
		}
		if r.Stage != Reflect || r.MoodsClosed {
			return Problem("Check-ins close once the room moves on from reflecting.")
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO moods (retro_id, user_id, mood) VALUES (?, ?, ?)
			ON CONFLICT (retro_id, user_id) DO UPDATE SET mood = excluded.mood`, retroID, userID, mood)
		return err
	})
}

// TeamMoods is a team's listed retros with enough check-ins to show, oldest
// first. Retros still reflecting are left out, as on their own boards.
func (s *Store) TeamMoods(ctx context.Context, teamID string) ([]RetroMood, error) {
	var out []RetroMood
	err := scanAll(ctx, s.db, &out, `SELECT * FROM (
			SELECT r.id, r.title, COALESCE(r.starts_at, r.created_at) AS at, AVG(m.mood), COUNT(*)
			FROM retros r JOIN moods m ON m.retro_id = r.id
			WHERE r.team_id = ? AND r.unlisted = 0 AND r.stage != ?
			GROUP BY r.id HAVING COUNT(*) >= ? ORDER BY at DESC, r.id DESC LIMIT 12
		) ORDER BY at, id`, []any{teamID, Reflect, MinMoods},
		func(r *sql.Rows, m *RetroMood) error {
			var at string
			if err := r.Scan(&m.RetroID, &m.Title, &at, &m.Average, &m.Count); err != nil {
				return err
			}
			var err error
			m.At, err = parseStamp(at)
			return err
		})
	return out, err
}
