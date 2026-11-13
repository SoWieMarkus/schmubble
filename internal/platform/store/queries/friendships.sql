-- name: GetFriendship :one
SELECT * FROM friendships WHERE user_low = @user_low AND user_high = @user_high;

-- name: CreateFriendRequest :one
INSERT INTO friendships (user_low, user_high, requested_by, status, created_at)
VALUES (@user_low, @user_high, @requested_by, 'pending', @now)
RETURNING *;

-- name: AcceptFriendRequest :execrows
-- Only the receiver of a pending request can accept it.
UPDATE friendships
SET status = 'accepted', responded_at = @now
WHERE user_low = @user_low AND user_high = @user_high
  AND status = 'pending' AND requested_by <> @accepted_by;

-- name: DeleteFriendship :execrows
DELETE FROM friendships WHERE user_low = @user_low AND user_high = @user_high;

-- name: ListFriendships :many
-- Every relation of a user (friends and open requests in both directions)
-- together with the other user.
SELECT sqlc.embed(f), sqlc.embed(u)
FROM friendships f
JOIN users u ON u.id = CASE WHEN f.user_low = @user_id THEN f.user_high ELSE f.user_low END
WHERE f.user_low = @user_id OR f.user_high = @user_id
ORDER BY u.display_name COLLATE NOCASE;

-- name: ListFriendIDs :many
SELECT CAST(CASE WHEN user_low = @user_id THEN user_high ELSE user_low END AS INTEGER) AS friend_id
FROM friendships
WHERE (user_low = @user_id OR user_high = @user_id) AND status = 'accepted';
