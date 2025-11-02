package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/shared/db"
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
