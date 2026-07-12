-- name: CreateProfile :one
INSERT INTO user_profiles (user_id, display_name, avatar, elo)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetProfileByUserID :one
SELECT * FROM user_profiles WHERE user_id = $1;

-- name: UpdateProfile :one
UPDATE user_profiles
SET display_name = $2, avatar = $3
WHERE user_id = $1
RETURNING *;
