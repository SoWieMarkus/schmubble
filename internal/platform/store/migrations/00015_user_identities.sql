-- +goose Up
-- Accounts that can log in through the login provider (OpenID Connect).
-- Accounts created that way have an empty password_hash.
CREATE TABLE user_identities (
    user_id    INTEGER  PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    issuer     TEXT     NOT NULL,
    -- Stable id of the user at the provider, the username there may change.
    subject    TEXT     NOT NULL,
    created_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    UNIQUE (issuer, subject)
);

-- +goose Down
DROP TABLE user_identities;
