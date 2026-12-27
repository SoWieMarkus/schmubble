-- +goose Up
-- How long a game takes (match.Mode): it decides the size of the bag and the
-- XP. Older games are classic, also those on the blitz board: they were
-- started with a whole bag.
ALTER TABLE games ADD COLUMN mode TEXT NOT NULL DEFAULT 'classic'
    CHECK (mode IN ('classic', 'blitz', 'marathon'));

-- +goose Down
ALTER TABLE games DROP COLUMN mode;
