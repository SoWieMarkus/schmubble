package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
)

type Profile struct {
	// The ID of the user who is the player
	UserID int64 `db:"user_id,primarykey" json:"userID"`
	// The display name of the player
	DisplayName string `db:"display_name" json:"displayName"`
	// The ID of the avatar associated with the player, if any
	Avatar string `db:"avatar" json:"avatar"`
	// The current Elo rating of the player
	Elo int `db:"elo" json:"elo"`
	// Whether the player is currently online
	Online bool `db:"online" json:"online"`
	// Timestamp of profile creation
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
}

func (Profile) TableName() string {
	return "user_profiles"
}

func (Profile) Indexes() []db.Index {
	return nil
}
