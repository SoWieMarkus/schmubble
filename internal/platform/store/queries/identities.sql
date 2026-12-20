-- name: CreateIdentity :exec
INSERT INTO user_identities (user_id, issuer, subject)
VALUES (@user_id, @issuer, @subject);

-- name: GetUserByIdentity :one
SELECT users.* FROM users
JOIN user_identities ON user_identities.user_id = users.id
WHERE user_identities.issuer = @issuer AND user_identities.subject = @subject;

-- name: CountIdentities :one
SELECT count(*) FROM user_identities WHERE user_id = ?;

-- name: DeleteIdentity :exec
DELETE FROM user_identities WHERE user_id = ?;
