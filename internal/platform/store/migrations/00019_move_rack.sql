-- +goose Up
-- The rack of the player before the move, as tiles.EncodeTiles(), for the
-- analysis of finished games. Empty for moves made before it was recorded.
-- It is secret while the game runs.
ALTER TABLE moves ADD COLUMN rack TEXT NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE moves DROP COLUMN rack;
