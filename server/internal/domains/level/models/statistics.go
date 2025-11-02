package models

import "github.com/SoWieMarkus/schmubble/server/internal/shared/db"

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
