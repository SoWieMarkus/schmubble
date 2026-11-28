-- +goose Up
-- The best move of a player in a daily challenge. Challenges are files on
-- the server (DAILY_DIR) identified by language and UTC day.
CREATE TABLE daily_scores (
    user_id    INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    language   TEXT     NOT NULL,
    -- UTC day of the challenge as YYYY-MM-DD.
    day        TEXT     NOT NULL,
    -- Score of the best move.
    score      INTEGER  NOT NULL,
    -- The best move as board.EncodeTilePlacements().
    placements TEXT     NOT NULL,
    -- Number of valid moves submitted.
    attempts   INTEGER  NOT NULL DEFAULT 1,
    -- When the best move was played.
    played_at  DATETIME NOT NULL,
    -- When the row changed for the last time.
    changed_at DATETIME NOT NULL,
    PRIMARY KEY (user_id, language, day)
);

-- Ranks all players of a challenge.
CREATE INDEX daily_scores_challenge ON daily_scores (language, day, score);
-- The days a user played, for the streak.
CREATE INDEX daily_scores_user_day ON daily_scores (user_id, day);

-- Items a user earned instead of unlocking them with XP, such as the skin of
-- an event of the daily challenges.
CREATE TABLE user_rewards (
    user_id    INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind       TEXT     NOT NULL CHECK (kind IN ('skin', 'avatar')),
    name       TEXT     NOT NULL,
    -- What earned it, for example 'event:advent-2026'.
    source     TEXT     NOT NULL,
    awarded_at DATETIME NOT NULL,
    PRIMARY KEY (user_id, kind, name)
);

-- +goose Down
DROP TABLE user_rewards;
DROP TABLE daily_scores;
