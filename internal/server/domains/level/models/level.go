package models

import (
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Note: Levels are not stored in the database.
// They are embedded in the binary and loaded from there.
type Level struct {
	// Level number
	Number int `json:"number"`
	// Language used in the level
	Language language.Code `json:"language"`
	// Board of the level
	Board string `json:"board"`
	// Tiles that are placed on the board at the start of the level
	Tiles string `json:"tiles"`
	// Initial rack for the player at the start of the level
	Rack string `json:"rack"`
	// Scores required to achieve different star ratings
	BronzeScore int `json:"bronze_score"`
	SilverScore int `json:"silver_score"`
	GoldScore   int `json:"gold_score"`
	// Best score that can be achieved in this level
	ChampionScore int `json:"champion_score"`
}

func (l Level) GetRack() tiles.Rack {
	rack, err := tiles.DecodeRack(l.Rack)
	if err != nil {
		panic(err)
	}
	return rack
}

func (l Level) GetBoard() *board.Board {
	b, err := board.FromString(l.Board)
	if err != nil {
		panic(err)
	}
	placements, err := board.DecodeTilePlacements(l.Tiles)
	if err != nil {
		panic(err)
	}
	if err := b.SetTile(placements...); err != nil {
		panic(err)
	}
	return b
}
