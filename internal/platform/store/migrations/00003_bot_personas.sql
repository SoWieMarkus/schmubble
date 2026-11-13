-- +goose Up
-- The persona of a bot seat (see assets/bots). bot_level stays the strength
-- the bot plays at, copied from the persona when the game was created.
-- NULL for humans and for bots of games created before personas existed.
ALTER TABLE game_players ADD COLUMN bot_id TEXT;

-- +goose Down
ALTER TABLE game_players DROP COLUMN bot_id;
