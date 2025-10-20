package models

import "github.com/SoWieMarkus/schmubble/server/internal/db"

type BotDifficulty string

type Bot struct {
	// Unique identifier for the bot
	ID int64 `db:"id,primarykey,autoincrement"`
	// Name of the bot
	Name string `db:"name"`
	// The average score the solving algorithm aims for
	AverageScore int `db:"average_score"`
	// AvatarID is the ID of the avatar associated with the bot, if any
	AvatarID *int64 `db:"avatar_id"`
}

func (Bot) TableName() string {
	return "bots"
}

func (Bot) Indexes() []db.Index {
	return []db.Index{}
}
