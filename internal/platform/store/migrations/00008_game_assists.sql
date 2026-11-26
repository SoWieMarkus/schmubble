-- +goose Up
-- Help the creator of a game turned on for every player (see pkg/assist):
-- rating a move against the best possible one and telling a player that no
-- word can be placed. Off for older games.
ALTER TABLE games ADD COLUMN assist_move_rating INTEGER NOT NULL DEFAULT 0;
ALTER TABLE games ADD COLUMN assist_no_move INTEGER NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE games DROP COLUMN assist_no_move;
ALTER TABLE games DROP COLUMN assist_move_rating;
