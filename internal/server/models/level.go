package models

import (
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Note: Levels are not stored in the database.
// They are embedded in the binary and loaded from there.
type Level struct {
	// Level number
	Number int `db:"number,primarykey" json:"number"`
	// Language used in the level
	Language language.Code `db:"language,primarykey" json:"language"`
	// Board of the level
	Board string `db:"board" json:"board"`
	// Tiles that are placed on the board at the start of the level
	Tiles string `db:"tiles" json:"tiles"`
	// Initial rack for the player at the start of the level
	Rack string `db:"rack" json:"rack"`
	// Scores required to achieve different star ratings
	BronzeScore int `db:"bronze_score" json:"bronze_score"`
	SilverScore int `db:"silver_score" json:"silver_score"`
	GoldScore   int `db:"gold_score" json:"gold_score"`
	// Best score that can be achieved in this level
	ChampionScore int `db:"champion_score" json:"champion_score"`
}

func (Level) TableName() string {
	return "levels"
}

func (Level) Indexes() []db.Index {
	return nil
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

type LevelResult struct {
	// Unique identifier for the level result entry
	UserID int64 `db:"user_id,primarykey"`
	// Level identifier
	LevelNumber int `db:"level_number,primarykey"`
	// Language code
	Language language.Code `db:"language,primarykey"`
	// Score achieved in the level
	Score int `db:"score"`
	// Solution used to complete the level
	Solution string `db:"solution"`
}

func (LevelResult) TableName() string {
	return "level_results"
}

func (LevelResult) Indexes() []db.Index {
	return nil
}

type LevelStatistics struct {
	// Unique identifier for the statistics entry
	UserID int64 `db:"user_id,primarykey"`
	// Amount of bronze scores achieved
	BronzeCount int `db:"bronze_count"`
	// Amount of silver scores achieved
	SilverCount int `db:"silver_count"`
	// Amount of gold scores achieved
	GoldCount int `db:"gold_count"`
	// Amount of champion scores achieved
	ChampionCount int `db:"champion_count"`
	// Level completed
	LevelsCompleted int `db:"levels_completed"`
}

func (LevelStatistics) TableName() string {
	return "level_statistics"
}

func (LevelStatistics) Indexes() []db.Index {
	return nil
}
