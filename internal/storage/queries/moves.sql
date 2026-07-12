-- name: CreateMove :one
INSERT INTO moves (game_id, player_id, turn_number, move_type, payload)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListMoves :many
SELECT * FROM moves WHERE game_id = $1 ORDER BY turn_number ASC;
