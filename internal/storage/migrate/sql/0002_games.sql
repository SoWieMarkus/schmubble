-- Games: one row per game aggregate. The bag is stored as an encoded string
-- (pkg/tiles Bag.Encode). state / current_player_index track turn progression.
CREATE TABLE games (
    id                   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    state                text NOT NULL,
    language_code        text NOT NULL,
    board_name           text NOT NULL DEFAULT 'default',
    bag                  text NOT NULL,
    current_player_index int NOT NULL DEFAULT 0,
    seed                 bigint NOT NULL,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);

-- Game players: a user's (or bot's) participation in a game. rack is encoded
-- (pkg/tiles EncodeTiles). user_id is null for bots.
CREATE TABLE game_players (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game_id    bigint NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    user_id    bigint REFERENCES users (id) ON DELETE SET NULL,
    is_bot     boolean NOT NULL DEFAULT false,
    rack       text NOT NULL DEFAULT '',
    ready      boolean NOT NULL DEFAULT false,
    active     boolean NOT NULL DEFAULT true,
    turn_order int NOT NULL DEFAULT 0,
    score      int NOT NULL DEFAULT 0
);

-- A user can only join a given game once (bots are exempt: user_id is null).
CREATE UNIQUE INDEX idx_game_players_game_user
    ON game_players (game_id, user_id)
    WHERE user_id IS NOT NULL;

CREATE INDEX idx_game_players_game_id ON game_players (game_id);

-- Moves: append-only turn history. Replaying these reconstructs the board.
CREATE TABLE moves (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    game_id     bigint NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    player_id   bigint NOT NULL REFERENCES game_players (id) ON DELETE CASCADE,
    turn_number int NOT NULL,
    move_type   text NOT NULL,
    payload     text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (game_id, turn_number)
);

CREATE INDEX idx_moves_game_id ON moves (game_id);
