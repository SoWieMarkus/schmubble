-- name: GetUserCoins :one
SELECT coins FROM users WHERE id = ?;

-- name: AddUserCoins :exec
UPDATE users SET coins = coins + @amount WHERE id = @id;

-- name: SpendUserCoins :execrows
-- Affects no row when the user has fewer coins than amount.
UPDATE users SET coins = coins - @amount WHERE id = @id AND coins >= @amount;

-- name: CreateUserUnlock :execrows
-- Affects no row when the user owns the item already.
INSERT INTO user_unlocks (user_id, kind, name, price, unlocked_at)
VALUES (@user_id, @kind, @name, @price, @unlocked_at)
ON CONFLICT (user_id, kind, name) DO NOTHING;

-- name: ListUserUnlocks :many
SELECT * FROM user_unlocks WHERE user_id = ? ORDER BY kind, name;

-- name: HasUserUnlock :one
SELECT EXISTS (
    SELECT 1 FROM user_unlocks WHERE user_id = @user_id AND kind = @kind AND name = @name
);
