-- A retro's summary can be shared outside thoughts by one link at a time.
CREATE TABLE summary_links (
    retro_id   TEXT PRIMARY KEY REFERENCES retros (id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    created_at TEXT NOT NULL
);
