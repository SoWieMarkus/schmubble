package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/core/schmubble"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type SchmubbleMove struct {
	ID int64 `db:"id,primarykey,autoincrement" json:"id"`
	// Game that this move belongs to
	GameID int64 `db:"game_id" json:"gameID"`
	// The player who made the move
	PlayerID int64 `db:"player_id" json:"playerID"`
	// Indicates if the player is a bot
	Bot bool `db:"bot" json:"bot"`
	// Turn number of the move in the game
	TurnNumber int `db:"turn_number" json:"turnNumber"`
	// Type of move, can be "play", "pass", "exchange", or "forfeit"
	Type schmubble.MoveType `db:"move_type" json:"type"`
	// Data associated with the move (e.g., played tiles and their positions)
	Data string `db:"move_data" json:"data"`
	// Timestamp when the move was created
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

func (SchmubbleMove) TableName() string {
	return "schmubble_moves"
}

func (SchmubbleMove) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_game_moves_game_id",
			ColumnNames: []string{"game_id", "turn_number"},
			Unique:      true,
		},
	}
}

// --- Implementing the schmubble.Move interface for SchmubbleMove ---

func (s SchmubbleMove) GetType() schmubble.MoveType {
	return s.Type
}

func (s SchmubbleMove) GetPayload() string {
	return s.Data
}

func (s *SchmubbleMove) SetTurnNumber(turnNumber int) {
	s.TurnNumber = turnNumber
}

func (s SchmubbleMove) GetTurnNumber() int {
	return s.TurnNumber
}
