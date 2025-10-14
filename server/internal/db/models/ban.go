package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type Ban struct {
	// Unique identifier for the ban record
	ID int64 `db:"id,primarykey,autoincrement"`
	// The ID of the user who is banned
	UserID int64 `db:"user_id"`
	// Reason for the ban
	Reason string `db:"reason"`
	// When the ban was created
	CreatedAt time.Time `db:"created_at"`
	// The ID of the admin or moderator who issued the ban
	BannedBy int64 `db:"banned_by"`
	// Time until the user is banned. Nil if the ban is permanent
	BannedUntil *time.Time `db:"banned_until"`
}

func (b *Ban) TableName() string {
	return "bans"
}

func (b *Ban) Indexes() []db.Index {
	return []db.Index{}
}
