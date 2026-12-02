-- +goose Up
-- XP for the daily challenges, paid once the day is over (daily.Service.PayOut):
-- one payout per player and day, for the language with the best result.
CREATE TABLE daily_xp (
    user_id  INTEGER  NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    -- UTC day of the challenge as YYYY-MM-DD.
    day      TEXT     NOT NULL,
    -- The language that paid, empty when none did.
    language TEXT     NOT NULL,
    xp       INTEGER  NOT NULL CHECK (xp >= 0),
    paid_at  DATETIME NOT NULL,
    PRIMARY KEY (user_id, day)
);

-- +goose Down
DROP TABLE daily_xp;
