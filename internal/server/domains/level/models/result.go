package models

import (
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

type Result struct {
	// Unique identifier for the level result entry
	UserID int64 `db:"user_id,primarykey"`
	// Level identifier
	LevelNumber int `db:"level_id,primarykey"`
	// Language code
	Language language.Code `db:"language,primarykey"`
	// Score achieved in the level
	Score int `db:"score"`
	// Solution used to complete the level
	Solution string `db:"solution"`
}

func (Result) TableName() string {
	return "level_results"
}

func (Result) Indexes() []db.Index {
	return nil
}
