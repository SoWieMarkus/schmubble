-- +goose Up
-- Games, their players and the moves made.
--
-- The game state is stored in the encodings of pkg/: the board layout as
-- board.Encode(), bag and racks as tiles.EncodeTiles() and move payloads as
-- board.EncodeTilePlacements() or tiles.EncodeTiles(). Tiles on the board are
-- not stored separately, they are replayed from the place moves.

CREATE TABLE games (
    id                 INTEGER PRIMARY KEY,
    language           TEXT     NOT NULL,
    -- Board layout, one line per row (see pkg/board).
    board              TEXT     NOT NULL,
    bag                TEXT     NOT NULL DEFAULT '',
    state              TEXT     NOT NULL DEFAULT 'waiting_for_players'
                                CHECK (state IN ('waiting_for_players', 'in_progress', 'abandoned', 'completed')),
    -- turn_order of the player whose turn it is.
    current_turn_order INTEGER  NOT NULL DEFAULT 0,
    created_by         INTEGER  REFERENCES users (id) ON DELETE SET NULL,
    -- Incremented on every change, clients use it to detect stale state.
    version            INTEGER  NOT NULL DEFAULT 0,
    created_at         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    updated_at         DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    started_at         DATETIME,
    turn_started_at    DATETIME,
    finished_at        DATETIME
);

CREATE INDEX games_state_idx ON games (state);

-- A seat in a game: a user or a bot. user_id becomes NULL when the account
-- is deleted, the seat stays so the game history remains readable.
CREATE TABLE game_players (
    id               INTEGER PRIMARY KEY,
    game_id          INTEGER  NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    seat             INTEGER  NOT NULL CHECK (seat BETWEEN 0 AND 3),
    user_id          INTEGER  REFERENCES users (id) ON DELETE SET NULL,
    bot_level        TEXT     CHECK (bot_level IN ('easy', 'medium', 'hard')),
    invite_status    TEXT     NOT NULL CHECK (invite_status IN ('pending', 'accepted', 'declined')),
    -- False once the player forfeited or declined.
    active           INTEGER  NOT NULL DEFAULT 1,
    -- Position in the turn rotation, equal to the seat.
    turn_order       INTEGER  NOT NULL,
    rack             TEXT     NOT NULL DEFAULT '',
    score            INTEGER  NOT NULL DEFAULT 0,
    -- Points won or lost by the final rack settlement.
    final_adjustment INTEGER  NOT NULL DEFAULT 0,
    won              INTEGER  NOT NULL DEFAULT 0,
    UNIQUE (game_id, seat)
);

CREATE INDEX game_players_user_id_idx ON game_players (user_id);
CREATE UNIQUE INDEX game_players_game_user_idx ON game_players (game_id, user_id) WHERE user_id IS NOT NULL;

CREATE TABLE moves (
    id             INTEGER PRIMARY KEY,
    game_id        INTEGER  NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    game_player_id INTEGER  NOT NULL REFERENCES game_players (id) ON DELETE CASCADE,
    turn_number    INTEGER  NOT NULL,
    type           TEXT     NOT NULL CHECK (type IN ('place', 'exchange', 'pass', 'forfeit')),
    payload        TEXT     NOT NULL DEFAULT '',
    score          INTEGER  NOT NULL DEFAULT 0,
    -- JSON array of the words formed: [{"word": "HAUS", "score": 12}]
    words          TEXT     NOT NULL DEFAULT '[]',
    created_at     DATETIME NOT NULL DEFAULT (strftime('%Y-%m-%d %H:%M:%f+00:00', 'now')),
    UNIQUE (game_id, turn_number)
);

CREATE INDEX moves_game_player_id_idx ON moves (game_player_id);

-- +goose Down
DROP TABLE moves;
DROP TABLE game_players;
DROP TABLE games;
