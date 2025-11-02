package models

import "github.com/SoWieMarkus/schmubble/server/internal/shared/db"

type BotDifficulty string

type Bot struct {
	// Unique identifier for the bot
	ID int64 `db:"id,primarykey,autoincrement"`
	// Name of the bot
	Name string `db:"name"`
	// The average score the solving algorithm aims for
	AverageScore int `db:"average_score"`
	// Avatar is the URL of the avatar associated with the bot, if any
	Avatar string `db:"avatar"`
}

func (Bot) TableName() string {
	return "bots"
}

func (Bot) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_bots_name",
			ColumnNames: []string{"name"},
			Unique:      true,
		},
	}
}
