-- +goose Up
-- Devices that get push notifications. A device belongs to the session it is
-- logged in with, so logging out also ends its notifications.
CREATE TABLE push_subscriptions (
    id         INTEGER  PRIMARY KEY,
    user_id    INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    session_id INTEGER  NOT NULL UNIQUE REFERENCES sessions (id) ON DELETE CASCADE,
    -- fcm: the Android app through Firebase Cloud Messaging, web: a browser.
    kind       TEXT     NOT NULL CHECK (kind IN ('fcm', 'web')),
    -- The Firebase installation id of the app or the push URL of the browser.
    endpoint   TEXT     NOT NULL UNIQUE,
    -- Keys of the browser that encrypt the messages, empty for apps.
    p256dh     TEXT     NOT NULL DEFAULT '',
    auth       TEXT     NOT NULL DEFAULT '',
    created_at DATETIME NOT NULL
);

CREATE INDEX push_subscriptions_user_id_idx ON push_subscriptions (user_id);

-- What a user wants to be notified about, on all of their devices.
CREATE TABLE push_settings (
    user_id      INTEGER PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    turns        INTEGER NOT NULL DEFAULT 1,
    daily        INTEGER NOT NULL DEFAULT 1,
    -- Local time of the daily reminder in minutes after midnight.
    daily_minute INTEGER NOT NULL DEFAULT 1140 CHECK (daily_minute BETWEEN 0 AND 1439),
    -- IANA time zone of the device that subscribed last.
    time_zone    TEXT    NOT NULL DEFAULT 'UTC',
    -- UTC day (YYYY-MM-DD) of the last challenge the user was reminded of.
    reminded_day TEXT    NOT NULL DEFAULT ''
);

-- The turn_started_at of the last turn that was handed to the notifications.
ALTER TABLE games ADD COLUMN turn_notified_at DATETIME;
-- Nobody is notified about turns from before this migration.
UPDATE games SET turn_notified_at = turn_started_at;

-- +goose Down
ALTER TABLE games DROP COLUMN turn_notified_at;
DROP TABLE push_settings;
DROP TABLE push_subscriptions;
