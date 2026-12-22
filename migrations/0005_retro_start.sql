-- When the meeting is, if someone said. It is only shown: people can write
-- before it, and anyone can move the stage early.
ALTER TABLE retros ADD COLUMN starts_at TEXT;
