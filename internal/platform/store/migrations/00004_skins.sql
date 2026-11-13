-- +goose Up
-- The design on the back of a user's tiles: 'default' or the name of an
-- embedded skin image (assets/skins).
ALTER TABLE users ADD COLUMN skin TEXT NOT NULL DEFAULT 'default';

-- +goose Down
ALTER TABLE users DROP COLUMN skin;
