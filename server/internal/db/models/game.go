package models

import (
	"time"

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
	Language string `db:"language"`
	// Board used in the game
	Board string `db:"board"`
}

func (Game) TableName() string {
	return "games"
}

func (Game) Indexes() []db.Index {
	return []db.Index{}
}
