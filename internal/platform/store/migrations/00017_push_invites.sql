-- +goose Up
-- Whether the user wants to be notified about invitations to games.
ALTER TABLE push_settings ADD COLUMN invites INTEGER NOT NULL DEFAULT 1;

-- Whether the invitation was handed to the notifications.
ALTER TABLE game_players ADD COLUMN invite_notified INTEGER NOT NULL DEFAULT 0;
-- Nobody is notified about invitations from before this migration.
UPDATE game_players SET invite_notified = 1;

-- +goose Down
ALTER TABLE game_players DROP COLUMN invite_notified;
ALTER TABLE push_settings DROP COLUMN invites;
