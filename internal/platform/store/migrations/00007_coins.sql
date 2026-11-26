-- +goose Up
-- Coins a user earned with medals in levels and not spent yet.
ALTER TABLE users ADD COLUMN coins INTEGER NOT NULL DEFAULT 0 CHECK (coins >= 0);

-- The highest medal ever paid out in coins for this level. It never goes
-- down, also when the thresholds of a level are rated again, so no medal is
-- paid twice. NULL for scores recorded before coins existed: they are paid
-- out once at startup (level.Service.Backfill).
ALTER TABLE level_scores ADD COLUMN rewarded_medal TEXT;

-- Skins and avatars a user bought in the shop. The defaults are free and
-- never listed here.
CREATE TABLE user_unlocks (
    user_id     INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind        TEXT     NOT NULL CHECK (kind IN ('skin', 'avatar')),
    name        TEXT     NOT NULL,
    -- Coins paid.
    price       INTEGER  NOT NULL,
    unlocked_at DATETIME NOT NULL,
    PRIMARY KEY (user_id, kind, name)
);

-- +goose Down
DROP TABLE user_unlocks;
ALTER TABLE level_scores DROP COLUMN rewarded_medal;
ALTER TABLE users DROP COLUMN coins;
