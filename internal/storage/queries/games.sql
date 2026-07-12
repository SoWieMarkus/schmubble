-- name: CreateGame :one
INSERT INTO games (state, language_code, board_name, bag, current_player_index, seed)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetGameByID :one
SELECT * FROM games WHERE id = $1;

-- name: GetGameForUpdate :one
SELECT * FROM games WHERE id = $1 FOR UPDATE;

-- name: UpdateGameState :exec
UPDATE games
SET bag = $2,
    state = $3,
    current_player_index = $4,
    updated_at = now()
WHERE id = $1;

-- name: ListGamesForUser :many
SELECT g.*
FROM games g
JOIN game_players gp ON gp.game_id = g.id
WHERE gp.user_id = $1
ORDER BY g.updated_at DESC;
