package models

import "github.com/SoWieMarkus/schmubble/internal/shared/db"

type BotDifficulty string

type Bot struct {
	// Unique identifier for the bot
	ID int64 `db:"id,primarykey" json:"id"`
	// Name of the bot
	Name string `db:"name" json:"name"`
	// The target score the solving algorithm aims for
	TargetScore int `db:"target_score" json:"targetScore"`
	// Avatar is the URL of the avatar associated with the bot, if any
	Avatar string `db:"avatar" json:"avatar"`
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
