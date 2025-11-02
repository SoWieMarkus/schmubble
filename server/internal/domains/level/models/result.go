package models

import "github.com/SoWieMarkus/schmubble/server/internal/shared/db"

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
	return nil
}
