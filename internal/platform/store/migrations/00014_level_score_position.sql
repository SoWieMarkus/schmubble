-- +goose Up
-- Content id of the position (pkg/level) a best move was played on. A level
-- that gets a new position under the same number makes its old scores
-- meaningless: they are removed on the next start, see level.Service.Prune.
-- Empty for scores recorded before positions were stored.
ALTER TABLE level_scores ADD COLUMN position_id TEXT NOT NULL DEFAULT '';
ALTER TABLE level_attempts ADD COLUMN position_id TEXT NOT NULL DEFAULT '';

-- The current position of every published level, written on every start from
-- the embedded level files, to find scores of positions that were replaced.
CREATE TABLE level_positions (
    language    TEXT    NOT NULL,
    level       INTEGER NOT NULL CHECK (level > 0),
    position_id TEXT    NOT NULL,
    PRIMARY KEY (language, level)
);

-- +goose Down
DROP TABLE level_positions;
ALTER TABLE level_attempts DROP COLUMN position_id;
ALTER TABLE level_scores DROP COLUMN position_id;
