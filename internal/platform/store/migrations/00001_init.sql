-- +goose Up
-- Accounts, sessions and friendships.
--
-- Timestamps are UTC text ("YYYY-MM-DD HH:MM:SS.fff+00:00"), the same layout
-- the Go driver writes, so they sort and compare correctly as strings. The
-- DATETIME declared type makes the driver scan them into time.Time.

CREATE TABLE users (
    id            INTEGER PRIMARY KEY,
    username      TEXT     NOT NULL UNIQUE COLLATE NOCASE CHECK (length(username) BETWEEN 3 AND 24),
    display_name  TEXT     NOT NULL CHECK (length(display_name) BETWEEN 1 AND 32),
    password_hash TEXT     NOT NULL,
    -- Name of an embedded avatar image (assets/avatars).
    avatar        TEXT     NOT NULL DEFAULT 'default',
    -- UI language of the website.
    locale        TEXT     NOT NULL DEFAULT 'en' CHECK (locale IN ('en', 'de')),
    created_at    DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    updated_at    DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    last_seen_at  DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now'))
);

-- Opaque session tokens. Only the SHA-256 hash is stored so a database leak
-- does not leak usable sessions.
CREATE TABLE sessions (
    id           INTEGER PRIMARY KEY,
    token_hash   BLOB     NOT NULL UNIQUE,
    user_id      INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    user_agent   TEXT     NOT NULL DEFAULT '',
    ip           TEXT     NOT NULL DEFAULT '',
    created_at   DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    last_seen_at DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    expires_at   DATETIME NOT NULL
);

CREATE INDEX sessions_user_id_idx ON sessions (user_id);
CREATE INDEX sessions_expires_at_idx ON sessions (expires_at);

-- One row per pair of users, stored with the smaller id first so a pair can
-- only exist once. requested_by tells who sent the request.
CREATE TABLE friendships (
    user_low     INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    user_high    INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    requested_by INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    status       TEXT     NOT NULL CHECK (status IN ('pending', 'accepted')),
    created_at   DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    responded_at DATETIME,
    PRIMARY KEY (user_low, user_high),
    CHECK (user_low < user_high),
    CHECK (requested_by IN (user_low, user_high))
);

CREATE INDEX friendships_user_high_idx ON friendships (user_high);

-- +goose Down
DROP TABLE friendships;
DROP TABLE sessions;
DROP TABLE users;
