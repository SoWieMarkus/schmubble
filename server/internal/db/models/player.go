package models

import "github.com/SoWieMarkus/schmubble/server/internal/db"

type Player struct {
	// The ID of the user who is the player
	UserID int64 `db:"user_id,primarykey"`
	// The display name of the player
	DisplayName string `db:"display_name"`
	// The ID of the avatar associated with the player, if any
	AvatarID *int64 `db:"avatar_id"`
	// The current Elo rating of the player
	Elo int `db:"elo"`
	// Whether the player is currently online
	Online bool `db:"online"`
}

func (Player) TableName() string {
	return "players"
}

func (Player) Indexes() []db.Index {
	return []db.Index{}
}
