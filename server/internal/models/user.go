package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type UserRole string

const (
	UserRoleUser      UserRole = "user"
	UserRoleModerator UserRole = "moderator"
	UserRoleAdmin     UserRole = "admin"
)

type User struct {
	// Unique identifier for the user
	ID int64 `db:"id,primarykey,autoincrement" json:"id"`
	// Username of the user
	Username string `db:"username" json:"-"`
	// Password of the user (hashed)
	Password string `db:"password" json:"-"`
	// Timestamp when the user was created
	CreatedAt time.Time `db:"created_at" json:"createdAt"`
	// Role of the user, can be "user", "moderator", or "admin"
	UserRole UserRole `db:"user_role" json:"userRole"`
}

func (User) TableName() string {
	return "users"
}

func (User) Indexes() []db.Index {
	return []db.Index{
		{
			Name:        "idx_users_username",
			ColumnNames: []string{"username"},
			Unique:      true,
		},
	}
}

type UserProfile struct {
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

func (UserProfile) TableName() string {
	return "user_profiles"
}

func (UserProfile) Indexes() []db.Index {
	return []db.Index{}
}

type UserProfileWithStatistics struct {
	UserProfile
	Statistics `json:"statistics"`
}
