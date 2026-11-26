-- name: GetUserXP :one
SELECT xp FROM users WHERE id = ?;

-- name: AddUserXP :exec
UPDATE users SET xp = xp + @amount WHERE id = @id;

-- name: AwardGamePlayerXP :execrows
-- Affects no row when the seat was paid out already.
UPDATE game_players SET xp_earned = @xp WHERE id = @id AND xp_earned IS NULL;

-- name: ListGamesWithUnpaidXP :many
-- Completed games with a human seat that has not been paid out yet.
SELECT DISTINCT g.id
FROM games g
JOIN game_players p ON p.game_id = g.id
WHERE g.state = 'completed'
  AND p.user_id IS NOT NULL
  AND p.invite_status = 'accepted'
  AND p.xp_earned IS NULL
ORDER BY g.id
LIMIT @lim;
