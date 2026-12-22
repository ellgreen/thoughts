CREATE TABLE moods (
    retro_id TEXT NOT NULL REFERENCES retros (id) ON DELETE CASCADE,
    user_id  TEXT NOT NULL REFERENCES users (id),
    mood     INTEGER NOT NULL CHECK (mood BETWEEN 1 AND 5),
    PRIMARY KEY (retro_id, user_id)
);

-- Set the first time a retro moves on from reflecting. Going back doesn't
-- reopen check-ins: one change between two averages would show whose it was.
ALTER TABLE retros ADD COLUMN moods_closed INTEGER NOT NULL DEFAULT 0;
