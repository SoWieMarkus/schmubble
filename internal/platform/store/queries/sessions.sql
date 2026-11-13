-- name: CreateSession :one
INSERT INTO sessions (token_hash, user_id, user_agent, ip, created_at, last_seen_at, expires_at)
VALUES (@token_hash, @user_id, @user_agent, @ip, @now, @now, @expires_at)
RETURNING *;

-- name: GetSessionWithUser :one
SELECT sqlc.embed(s), sqlc.embed(u)
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = @token_hash AND s.expires_at > @now;

-- name: TouchSession :exec
UPDATE sessions
SET last_seen_at = @now,
    expires_at   = @expires_at
WHERE id = @id;

-- name: ListSessions :many
SELECT * FROM sessions
WHERE user_id = @user_id AND expires_at > @now
ORDER BY last_seen_at DESC;

-- name: DeleteSessionByHash :exec
DELETE FROM sessions WHERE token_hash = ?;

-- name: DeleteSession :execrows
DELETE FROM sessions WHERE id = @id AND user_id = @user_id;

-- name: DeleteOtherSessions :exec
DELETE FROM sessions WHERE user_id = @user_id AND id <> @keep_id;

-- name: DeleteExpiredSessions :execrows
DELETE FROM sessions WHERE expires_at <= @now;
