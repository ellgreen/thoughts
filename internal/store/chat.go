package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// BoardChat is there when the retro's team has somewhere to post. It has no
// webhook URL, so a board can't give one away.
type BoardChat struct {
	Kind string
	// PostedAt is when the retro's actions were last posted.
	PostedAt string
}

func boardChatIn(ctx context.Context, q querier, retroID string) (*BoardChat, error) {
	var c BoardChat
	err := q.QueryRowContext(ctx, `SELECT w.kind, COALESCE(r.actions_posted_at, '') FROM retros r JOIN team_webhooks w ON w.team_id = r.team_id WHERE r.id = ?`, retroID).
		Scan(&c.Kind, &c.PostedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &c, err
}

func (s *Store) SetTeamWebhook(ctx context.Context, teamID, kind, url string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO team_webhooks (team_id, kind, url, created_at) VALUES (?, ?, ?, ?)
		ON CONFLICT (team_id) DO UPDATE SET kind = excluded.kind, url = excluded.url, created_at = excluded.created_at`,
		teamID, kind, url, stamp(s.now()))
	return err
}

func (s *Store) RemoveTeamWebhook(ctx context.Context, teamID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM team_webhooks WHERE team_id = ?`, teamID)
	return err
}

func (s *Store) TeamWebhook(ctx context.Context, teamID string) (kind, url string, err error) {
	err = s.db.QueryRowContext(ctx, `SELECT kind, url FROM team_webhooks WHERE team_id = ?`, teamID).Scan(&kind, &url)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", ErrNotFound
	}
	return kind, url, err
}

// ClaimActionsPost records a post before it's sent, so two people pressing
// at once send one. seen is the last post the person knew about. undo puts
// things back when sending fails.
func (s *Store) ClaimActionsPost(ctx context.Context, retroID, seen string) (undo func(context.Context) error, err error) {
	at := s.now().UTC().Format(time.RFC3339Nano)
	res, err := s.db.ExecContext(ctx, `UPDATE retros SET actions_posted_at = ? WHERE id = ? AND COALESCE(actions_posted_at, '') = ?`, at, retroID, seen)
	if err != nil {
		return nil, err
	}
	if n, err := res.RowsAffected(); err != nil {
		return nil, err
	} else if n == 0 {
		return nil, Problem("Someone else just posted these.")
	}
	return func(ctx context.Context) error {
		_, err := s.db.ExecContext(ctx, `UPDATE retros SET actions_posted_at = ? WHERE id = ? AND actions_posted_at = ?`, nullable(seen), retroID, at)
		return err
	}, nil
}

// TeamsToRemind is every team with a webhook and open actions due on dueOn
// that hasn't been reminded on day yet.
func (s *Store) TeamsToRemind(ctx context.Context, day, dueOn string) ([]Team, error) {
	var out []Team
	err := scanAll(ctx, s.db, &out, `SELECT t.id, t.slug, t.name FROM teams t JOIN team_webhooks w ON w.team_id = t.id
		WHERE COALESCE(t.reminded_on, '') < ? AND EXISTS (SELECT 1 FROM actions a JOIN retros r ON r.id = a.retro_id
			WHERE r.team_id = t.id AND r.unlisted = 0 AND a.due_on = ? AND a.done_at IS NULL AND a.closed IS NULL)
		ORDER BY t.id`, []any{day, dueOn},
		func(r *sql.Rows, t *Team) error { return r.Scan(&t.ID, &t.Slug, &t.Name) })
	return out, err
}

// ClaimReminder is true for the first caller on a day. Claiming comes before
// sending: a crash in between loses a reminder rather than repeating it.
func (s *Store) ClaimReminder(ctx context.Context, teamID, day string) (bool, error) {
	res, err := s.db.ExecContext(ctx, `UPDATE teams SET reminded_on = ? WHERE id = ? AND COALESCE(reminded_on, '') < ?`, day, teamID, day)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

func (s *Store) TeamActionsDue(ctx context.Context, teamID, dueOn string) ([]OpenAction, error) {
	return s.openActions(ctx, `r.team_id = ? AND r.unlisted = 0 AND a.due_on = ?`, teamID, dueOn)
}
