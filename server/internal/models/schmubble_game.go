package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/schmubble"
	"github.com/SoWieMarkus/schmubble/core/tiles"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type SchmubbleGame struct {
	// Unique identifier for the game
	ID int64 `db:"id,primarykey,autoincrement" json:"id"`
	// Flags to indicate current state of the game.
	// Active means if the game is currently still ongoing.
	// Started indicates if the game has ever been started.
	// active	| started	| state
	// --------------------------------
	// false	| false  	| game.GameStateAbandoned
	// false 	| true		| game.GameStateCompleted
	// true 	| false		| game.GameStateWaitingForPlayers
	// true		| true		| game.GameStateInProgress
	Active  bool `db:"active" json:"active"`
	Started bool `db:"started" json:"started"`
	// ID of the user who created the game
	CreatorID int64 `db:"creator_id" json:"creatorID"`
	// Timestamp when the game was created
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	// Language of the game (e.g., "en", "de")
	Language dictionary.LanguageCode `db:"language" json:"language"`
	// Index of the current participant
	CurrentTurnIndex int `db:"current_turn_index" json:"currentTurnIndex"`
	// Remaining tiles in the bag
	Bag string `db:"tile_bag" json:"-"`
	// Board pattern that is used for this game
	Board *string `db:"board" json:"board"`
}

func (SchmubbleGame) TableName() string {
	return "schmubble_games"
}

func (SchmubbleGame) Indexes() []db.Index {
	return []db.Index{}
}

// --- Implementing the schmubble.Game interface for SchmubbleGame ---

func (g *SchmubbleGame) SetState(state schmubble.GameState) {
	switch state {
	case schmubble.GameStateAbandoned:
		g.Active = false
		g.Started = false
	case schmubble.GameStateCompleted:
		g.Active = false
		g.Started = true
	case schmubble.GameStateInProgress:
		g.Active = true
		g.Started = true
	case schmubble.GameStateWaitingForPlayers:
		g.Active = true
		g.Started = false
	}
}

func (g SchmubbleGame) GetState() schmubble.GameState {
	if !g.Started && !g.Active {
		return schmubble.GameStateAbandoned
	}
	if g.Started && !g.Active {
		return schmubble.GameStateCompleted
	}
	if g.Started && g.Active {
		return schmubble.GameStateInProgress
	}
	return schmubble.GameStateWaitingForPlayers
}

func (g SchmubbleGame) GetBag() tiles.Bag {
	bag, err := tiles.DecodeBag(g.Bag)
	if err != nil {
		panic("failed to decode tile bag: " + err.Error())
	}
	return bag
}

func (g *SchmubbleGame) SetBag(bag tiles.Bag) {
	g.Bag = bag.Encode()
}

// Convert the board string to a board.Board instance
func (g SchmubbleGame) GetBoard() *board.Board {
	if g.Board == nil {
		defaultBoard, err := board.Default()
		if err != nil {
			panic("failed to load default board: " + err.Error())
		}
		return defaultBoard
	}

	b, err := board.FromString(*g.Board)
	if err != nil {
		panic("failed to load board from string: " + err.Error())
	}
	return b
}

func (g SchmubbleGame) GetCurrentPlayerIndex() int {
	return g.CurrentTurnIndex
}

func (g *SchmubbleGame) SetCurrentPlayerIndex(index int) {
	g.CurrentTurnIndex = index
}

func (g SchmubbleGame) GetID() int64 {
	return g.ID
}
