-- name: CreateGamePlayer :one
INSERT INTO game_players (game_id, user_id, is_bot, rack, ready, active, turn_order, score)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: ListGamePlayers :many
SELECT * FROM game_players WHERE game_id = $1 ORDER BY id ASC;

-- name: GetGamePlayer :one
SELECT * FROM game_players WHERE id = $1;

-- name: GetGamePlayerByUser :one
SELECT * FROM game_players WHERE game_id = $1 AND user_id = $2;

-- name: UpdateGamePlayer :exec
UPDATE game_players
SET rack = $2,
    ready = $3,
    active = $4,
    turn_order = $5,
    score = $6
WHERE id = $1;

-- name: SetGamePlayerReady :exec
UPDATE game_players SET ready = $2 WHERE id = $1;
