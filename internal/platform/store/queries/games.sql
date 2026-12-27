-- name: CreateGame :one
INSERT INTO games (language, dictionary, board, mode, created_by, assist_move_rating, assist_no_move, created_at, updated_at)
VALUES (@language, @dictionary, @board, @mode, @created_by, @assist_move_rating, @assist_no_move, @now, @now)
RETURNING *;

-- name: GetGame :one
SELECT * FROM games WHERE id = ?;

-- name: UpdateGame :execrows
-- Optimistic update: fails when somebody else changed the game meanwhile.
UPDATE games
SET bag                = @bag,
    state              = @state,
    current_turn_order = @current_turn_order,
    started_at         = @started_at,
    turn_started_at    = @turn_started_at,
    finished_at        = @finished_at,
    updated_at         = @now,
    version            = version + 1
WHERE id = @id AND version = @version;

-- name: CreateGamePlayer :one
INSERT INTO game_players (game_id, seat, user_id, bot_level, bot_id, invite_status, active, turn_order)
VALUES (@game_id, @seat, @user_id, @bot_level, @bot_id, @invite_status, @active, @seat)
RETURNING *;

-- name: ListGamePlayers :many
SELECT * FROM game_players WHERE game_id = ? ORDER BY seat;

-- name: ListPlayersOfGames :many
SELECT * FROM game_players WHERE game_id IN (sqlc.slice(game_ids)) ORDER BY game_id, seat;

-- name: UpdateGamePlayer :exec
UPDATE game_players
SET invite_status    = @invite_status,
    active           = @active,
    turn_order       = @turn_order,
    rack             = @rack,
    score            = @score,
    final_adjustment = @final_adjustment,
    won              = @won
WHERE id = @id;

-- name: CreateMove :exec
INSERT INTO moves (game_id, game_player_id, turn_number, type, payload, score, words, rack, created_at)
VALUES (@game_id, @game_player_id, @turn_number, @type, @payload, @score, @words, @rack, @now);

-- name: ListMoves :many
SELECT * FROM moves WHERE game_id = ? ORDER BY turn_number;

-- name: ListGamesOfUser :many
-- Games a user takes part in, filtered by state, most recently changed first.
-- Games the user declined are left out. The limit is fixed in SQL because
-- sqlc numbers parameters after a slice wrongly.
SELECT g.*
FROM games g
JOIN game_players p ON p.game_id = g.id
WHERE p.user_id = @user_id
  AND p.invite_status <> 'declined'
  AND g.state IN (sqlc.slice(states))
ORDER BY g.updated_at DESC
LIMIT 100;

-- name: ListActiveGameIDsOfUser :many
SELECT g.id
FROM games g
JOIN game_players p ON p.game_id = g.id
WHERE p.user_id = @user_id
  AND p.active = 1
  AND p.invite_status <> 'declined'
  AND g.state IN ('waiting_for_players', 'in_progress');

-- name: ListCoPlayerIDsOfUser :many
-- Other accounts in the waiting and running games of a user, to tell them
-- about presence.
SELECT DISTINCT CAST(o.user_id AS INTEGER) AS co_player_id
FROM game_players p
JOIN games g ON g.id = p.game_id
JOIN game_players o ON o.game_id = p.game_id
WHERE p.user_id = @user_id
  AND p.invite_status <> 'declined'
  AND o.user_id IS NOT NULL
  AND o.user_id <> @user_id
  AND o.invite_status <> 'declined'
  AND g.state IN ('waiting_for_players', 'in_progress');

-- name: CountActiveGamesOfUser :one
-- Same games as ListActiveGameIDsOfUser, see game.MaxActiveGames.
SELECT CAST(COUNT(*) AS INTEGER) AS active_games
FROM games g
JOIN game_players p ON p.game_id = g.id
WHERE p.user_id = @user_id
  AND p.active = 1
  AND p.invite_status <> 'declined'
  AND g.state IN ('waiting_for_players', 'in_progress');

-- name: ListGamesWaitingForBot :many
-- In progress games where a bot is on turn, used to resume bots on start.
SELECT g.id
FROM games g
JOIN game_players p ON p.game_id = g.id AND p.turn_order = g.current_turn_order
WHERE g.state = 'in_progress' AND p.bot_level IS NOT NULL AND p.active = 1;

-- name: GetUserGameStats :one
-- The best score only counts classic games: a marathon has twice the tiles.
SELECT
    CAST(COUNT(*) AS INTEGER)                    AS games_finished,
    CAST(COALESCE(SUM(p.won), 0) AS INTEGER)     AS games_won,
    CAST(COALESCE(MAX(CASE WHEN g.mode = 'classic' THEN p.score END), 0) AS INTEGER) AS best_game_score
FROM game_players p
JOIN games g ON g.id = p.game_id
WHERE p.user_id = @user_id AND g.state = 'completed' AND p.invite_status = 'accepted';

-- name: GetUserBestMove :one
SELECT m.score, m.words
FROM moves m
JOIN game_players p ON p.id = m.game_player_id
WHERE p.user_id = @user_id AND m.type = 'place'
ORDER BY m.score DESC, m.created_at
LIMIT 1;

-- name: ListOverdueGames :many
-- In progress games where a human is on turn since before cutoff, see
-- game.TurnTimeout.
SELECT g.id
FROM games g
JOIN game_players p ON p.game_id = g.id AND p.turn_order = g.current_turn_order
WHERE g.state = 'in_progress'
  AND p.bot_level IS NULL
  AND p.active = 1
  AND g.turn_started_at < @cutoff;

-- name: TakeWaitingTurns :many
-- Games where a human is on turn since before cutoff and that were not
-- returned for this turn yet. Each turn is returned only once.
UPDATE games
SET turn_notified_at = turn_started_at
WHERE games.state = 'in_progress'
  AND games.turn_started_at < @cutoff
  AND (games.turn_notified_at IS NULL OR games.turn_notified_at <> games.turn_started_at)
  AND EXISTS (
    SELECT 1 FROM game_players p
    WHERE p.game_id = games.id
      AND p.turn_order = games.current_turn_order
      AND p.user_id IS NOT NULL
      AND p.active = 1
  )
RETURNING games.id;

-- name: TakeWaitingInvites :many
-- Invitations from before cutoff that nobody answered and that were not
-- returned yet. Each invitation is returned only once.
UPDATE game_players
SET invite_notified = 1
WHERE game_players.invite_notified = 0
  AND game_players.invite_status = 'pending'
  AND game_players.user_id IS NOT NULL
  AND game_players.game_id IN (
    SELECT g.id FROM games g
    WHERE g.state = 'waiting_for_players' AND g.created_at < @cutoff
  )
RETURNING game_players.id, game_players.game_id;
