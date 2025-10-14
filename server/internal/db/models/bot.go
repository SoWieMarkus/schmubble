package models

import "github.com/SoWieMarkus/schmubble/server/internal/db"

type Bot struct {
	// Unique identifier for the bot
	ID int64 `db:"id,primarykey,autoincrement"`
	// Name of the bot
	Name string `db:"name"`
	// Difficulty level of the bot (e.g., "easy", "medium", "hard")
	Difficulty string `db:"difficulty"`
	// AvatarID is the ID of the avatar associated with the bot, if any
	AvatarID *int64 `db:"avatar_id"`
}

func (b *Bot) TableName() string {
	return "bots"
}

func (b *Bot) Indexes() []db.Index {
	return []db.Index{}
}
