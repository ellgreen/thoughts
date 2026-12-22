-- One incoming webhook per team. The URL is a secret, but it has to be sent,
-- so it can't be hashed; it never leaves the server again once saved.
CREATE TABLE team_webhooks (
    team_id    TEXT PRIMARY KEY REFERENCES teams (id) ON DELETE CASCADE,
    kind       TEXT NOT NULL CHECK (kind IN ('slack', 'teams')),
    url        TEXT NOT NULL,
    created_at TEXT NOT NULL
);

-- The last day a team was reminded about actions due. On teams, so replacing
-- the webhook doesn't remind anyone twice.
ALTER TABLE teams ADD COLUMN reminded_on TEXT;

ALTER TABLE retros ADD COLUMN actions_posted_at TEXT;
