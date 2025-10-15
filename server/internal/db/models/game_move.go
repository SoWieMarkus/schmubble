package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type GameMoveType string

const (
	// Type of the move when a player plays tiles on the board
	GameMoveTypePlay GameMoveType = "play"
	// Type of the move when a player passes their turn
	GameMoveTypePass GameMoveType = "pass"
	// Type of the move when a player exchanges tiles from their rack
	GameMoveTypeExchange GameMoveType = "exchange"
	// Type of the move when a player forfeits the game
	GameMoveTypeForfeit GameMoveType = "forfeit"
)

type GameMove struct {
	// Game that this move belongs to
	GameID int64 `db:"game_id,primarykey"`
	// The turn number of the move
	Turn int `db:"turn,primarykey"`
	// The participant who made the move
	ParticipantID int64 `db:"participant_id"`
	// Type of move, can be "play", "pass", "exchange", or "forfeit"
	Type GameMoveType `db:"move_type"`
	// Data associated with the move (e.g., played tiles and their positions)
	Data []byte `db:"move_data"`
	// Timestamp when the move was created
	CreatedAt time.Time `db:"created_at"`
}

func (GameMove) TableName() string {
	return "game_moves"
}

func (GameMove) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_game_moves_game_id",
			ColumnNames: []string{"game_id"},
		},
	}
}
