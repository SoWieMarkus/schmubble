package models

import "github.com/SoWieMarkus/schmubble/server/internal/shared/db"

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
