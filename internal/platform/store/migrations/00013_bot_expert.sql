-- +goose Up
-- Bots get a fourth level, expert, above hard. SQLite can not change the
-- CHECK of a column, and rebuilding game_players would delete the moves
-- through their foreign key. So bot_level is swapped for a new column with
-- the wider CHECK. It moves to the end of the table.
ALTER TABLE game_players RENAME COLUMN bot_level TO bot_level_old;
ALTER TABLE game_players ADD COLUMN bot_level TEXT CHECK (bot_level IN ('easy', 'medium', 'hard', 'expert'));
UPDATE game_players SET bot_level = bot_level_old;
ALTER TABLE game_players DROP COLUMN bot_level_old;

-- +goose Down
-- Expert bots play on as hard ones.
ALTER TABLE game_players RENAME COLUMN bot_level TO bot_level_new;
ALTER TABLE game_players ADD COLUMN bot_level TEXT CHECK (bot_level IN ('easy', 'medium', 'hard'));
UPDATE game_players SET bot_level = CASE bot_level_new WHEN 'expert' THEN 'hard' ELSE bot_level_new END;
ALTER TABLE game_players DROP COLUMN bot_level_new;
