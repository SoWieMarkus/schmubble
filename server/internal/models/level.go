package models

import "github.com/SoWieMarkus/schmubble/server/internal/db"

type Level struct {
	// Unique identifier for the level
	ID int64 `db:"id,primarykey,autoincrement"`
	// Level number
	Number int `db:"number"`
	// Tiles that are placed on the board at the start of the level
	Tiles string `db:"tiles"`
	// Initial rack for the player at the start of the level
	Rack string `db:"rack"`
	// Scores required to achieve different star ratings
	BronzeScore int `db:"bronze_score"`
	SilverScore int `db:"silver_score"`
	GoldScore   int `db:"gold_score"`
	// Best score that can be achieved in this level
	ChampionScore int `db:"champion_score"`
}

func (Level) TableName() string {
	return "levels"
}

func (Level) Indexes() []db.Index {
	return []db.Index{
		{
			Name:   "idx_levels_number",
			Unique: true,
			ColumnNames: []string{
				"number",
			},
		},
	}
}

type LevelResult struct {
	// Unique identifier for the level result entry
	UserID int64 `db:"user_id,primarykey"`
	// Level identifier
	LevelID int64 `db:"level_id,primarykey"`
	// Score achieved in the level
	Score int `db:"score"`
	// Solution used to complete the level
	Solution string `db:"solution"`
}

func (LevelResult) TableName() string {
	return "level_results"
}

func (LevelResult) Indexes() []db.Index {
	return []db.Index{
		{
			Name:   "idx_level_results_user_level",
			Unique: true,
			ColumnNames: []string{
				"user_id",
				"level_id",
			},
		},
	}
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
	return []db.Index{}
}
