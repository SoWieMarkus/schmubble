-- name: CreateUser :one
INSERT INTO users (username, display_name, password_hash, locale)
VALUES (@username, @display_name, @password_hash, @locale)
RETURNING *;

-- name: GetUser :one
SELECT * FROM users WHERE id = ?;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = ?;

-- name: SearchUsers :many
-- Prefix search on username and display name, case insensitive.
SELECT * FROM users
WHERE id <> @exclude_id
  AND (username LIKE @pattern OR display_name LIKE @pattern)
ORDER BY username COLLATE NOCASE
LIMIT @lim;

-- name: UpdateUserProfile :one
UPDATE users
SET display_name = @display_name,
    avatar       = @avatar,
    locale       = @locale,
    updated_at   = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id
RETURNING *;

-- name: UpdateUserPassword :exec
UPDATE users
SET password_hash = @password_hash,
    updated_at    = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id;

-- name: TouchUserLastSeen :exec
UPDATE users SET last_seen_at = @now WHERE id = @id;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = ?;

-- name: ListUsersByIDs :many
SELECT * FROM users WHERE id IN (sqlc.slice(ids));

-- name: UpdateUserSkin :one
UPDATE users
SET skin       = @skin,
    updated_at = strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')
WHERE id = @id
RETURNING *;
