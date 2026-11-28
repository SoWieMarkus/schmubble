-- +goose Up
-- Timed out forfeits were numbered one too high, which left a gap in the
-- turn numbers. The next move of such a game then collided with the forfeit
-- and the game got stuck. Number the moves of every game 0..n-1 again,
-- keeping their order. The detour through negative numbers keeps the unique
-- (game_id, turn_number) index valid while rows are updated. A helper table
-- holds the new numbers because sqlc cannot parse UPDATE ... FROM.
CREATE TABLE move_renumber (
    id INTEGER PRIMARY KEY,
    rn INTEGER NOT NULL
);
INSERT INTO move_renumber (id, rn)
SELECT id, ROW_NUMBER() OVER (PARTITION BY game_id ORDER BY turn_number) - 1
FROM moves;
UPDATE moves
SET turn_number = -1 - (SELECT rn FROM move_renumber WHERE move_renumber.id = moves.id);
UPDATE moves SET turn_number = -1 - turn_number WHERE turn_number < 0;
DROP TABLE move_renumber;

-- +goose Down
-- Nothing to undo: the old numbers were wrong.
SELECT 1;
