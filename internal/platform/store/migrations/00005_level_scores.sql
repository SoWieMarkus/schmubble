-- +goose Up
-- The best move of a player in a single player level. Levels are embedded
-- files (assets/levels) identified by language and number.
CREATE TABLE level_scores (
    user_id    INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    language   TEXT     NOT NULL,
    level      INTEGER  NOT NULL CHECK (level > 0),
    -- Score of the best move.
    score      INTEGER  NOT NULL,
    -- The best move as board.EncodeTilePlacements().
    placements TEXT     NOT NULL,
    -- Number of valid moves submitted.
    attempts   INTEGER  NOT NULL DEFAULT 1,
    created_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    -- When the best score was reached.
    updated_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    PRIMARY KEY (user_id, language, level)
);

-- +goose Down
DROP TABLE level_scores;
