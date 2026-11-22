-- +goose Up
-- Content id of the dictionary a game is played with (see pkg/content). A
-- game keeps its dictionary until it ends, even when a newer one is
-- published. Empty for games created before dictionaries had ids: they use
-- the current dictionary.
ALTER TABLE games ADD COLUMN dictionary TEXT NOT NULL DEFAULT '';

-- When the best move was played. For moves played offline this is the time
-- on the device, otherwise the time the server received it. Of equal scores
-- the one played first is kept.
ALTER TABLE level_scores ADD COLUMN played_at DATETIME NOT NULL DEFAULT '1970-01-01 00:00:00.000+00:00';
-- When the row changed for the last time, also by an attempt that did not
-- beat the best move. Clients sync the changes since a point in time.
ALTER TABLE level_scores ADD COLUMN changed_at DATETIME NOT NULL DEFAULT '1970-01-01 00:00:00.000+00:00';
UPDATE level_scores SET played_at = updated_at, changed_at = updated_at;
CREATE INDEX level_scores_changed ON level_scores (user_id, changed_at);

-- Moves played offline and synced later, by the id the client gave them.
-- A move sent twice is counted once.
CREATE TABLE level_attempts (
    attempt_id  TEXT     PRIMARY KEY,
    user_id     INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    language    TEXT     NOT NULL,
    level       INTEGER  NOT NULL CHECK (level > 0),
    score       INTEGER  NOT NULL,
    played_at   DATETIME NOT NULL,
    received_at DATETIME NOT NULL
);

-- +goose Down
DROP TABLE level_attempts;
DROP INDEX level_scores_changed;
ALTER TABLE level_scores DROP COLUMN changed_at;
ALTER TABLE level_scores DROP COLUMN played_at;
ALTER TABLE games DROP COLUMN dictionary;
