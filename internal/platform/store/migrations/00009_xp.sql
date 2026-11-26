-- +goose Up
-- Coins and the shop are replaced by experience points (XP) and levels
-- (see pkg/progress). Coins were never live, so nothing is converted.
DROP TABLE user_unlocks;
ALTER TABLE users DROP COLUMN coins;

-- Total XP of a user. The level is computed from it.
ALTER TABLE users ADD COLUMN xp INTEGER NOT NULL DEFAULT 0 CHECK (xp >= 0);

-- Pay out medals again, now as XP (level.Service.Backfill at startup).
UPDATE level_scores SET rewarded_medal = NULL;

-- XP the player earned with the game, NULL until a completed game paid it
-- out (game.Service.BackfillXP pays games finished before XP existed).
ALTER TABLE game_players ADD COLUMN xp_earned INTEGER;

-- +goose Down
ALTER TABLE game_players DROP COLUMN xp_earned;
ALTER TABLE users DROP COLUMN xp;
ALTER TABLE users ADD COLUMN coins INTEGER NOT NULL DEFAULT 0 CHECK (coins >= 0);
CREATE TABLE user_unlocks (
    user_id     INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    kind        TEXT     NOT NULL CHECK (kind IN ('skin', 'avatar')),
    name        TEXT     NOT NULL,
    price       INTEGER  NOT NULL,
    unlocked_at DATETIME NOT NULL,
    PRIMARY KEY (user_id, kind, name)
);
