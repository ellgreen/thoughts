package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
)

// ShareSummary makes the public link to a retro's summary and returns its
// token; only the hash is kept, so a second call replaces the first link.
func (s *Store) ShareSummary(ctx context.Context, retroID string) (string, error) {
	token := rand.Text()
	err := s.inTx(ctx, func(tx *sql.Tx) error {
		r, err := retroIn(ctx, tx, retroID)
		if err != nil {
			return err
		}
		if r.Stage != Discuss {
			return Problem("There's a summary to share once the retro is being discussed.")
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO summary_links (retro_id, token_hash, created_at) VALUES (?, ?, ?)
			ON CONFLICT (retro_id) DO UPDATE SET token_hash = excluded.token_hash, created_at = excluded.created_at`,
			retroID, hash(token), stamp(s.now()))
		return err
	})
	return token, err
}

func (s *Store) StopSharingSummary(ctx context.Context, retroID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM summary_links WHERE retro_id = ?`, retroID)
	return err
}

func (s *Store) SummaryShared(ctx context.Context, retroID string) (bool, error) {
	var on bool
	err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM summary_links WHERE retro_id = ?)`, retroID).Scan(&on)
	return on, err
}

// SharedBoard is the retro a public link points at. A retro moved back out
// of discussion is not found, because its vote totals are private again.
func (s *Store) SharedBoard(ctx context.Context, token string) (Board, error) {
	var id string
	err := s.db.QueryRowContext(ctx, `SELECT l.retro_id FROM summary_links l JOIN retros r ON r.id = l.retro_id
		WHERE l.token_hash = ? AND r.stage = ?`, hash(token), Discuss).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return Board{}, ErrNotFound
	}
	if err != nil {
		return Board{}, err
	}
	b, err := s.Board(ctx, id)
	if err == nil && b.Retro.Stage != Discuss {
		return Board{}, ErrNotFound
	}
	return b, err
}
