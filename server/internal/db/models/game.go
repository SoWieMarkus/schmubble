package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type GameStatus string

const (
	// Waiting for players to accept invitation
	GameStatusWaiting GameStatus = "waiting"
	// Game is currently in progress
	GameStatusInProgress GameStatus = "in_progress"
	// Game has finished
	GameStatusFinished GameStatus = "finished" // Spiel beendet
)

type Game struct {
	// Unique identifier for the game
	ID int64 `db:"id,primarykey,autoincrement"`
	// Indicates if the game is currently active
	Status GameStatus `db:"status"`
	// ID of the user who created the game
	CreatorID int64 `db:"creator_id"`
	// Timestamp when the game was created
	CreatedAt time.Time `db:"created_at"`
	// Language of the game (e.g., "en", "de")
	Language dictionary.LanguageCode `db:"language"`
	// Board used in the game. Nil if default board is used
	Board *string `db:"board"`
	// Current turn number
	Turn int `db:"turn"`
	// Index of the current participant
	CurrentParticipant int64 `db:"current_participant"`
	// Remaining tiles in the bag
	TileBag []byte `db:"tile_bag"`
}

func (Game) TableName() string {
	return "games"
}

func (Game) Indexes() []db.Index {
	return []db.Index{}
}
