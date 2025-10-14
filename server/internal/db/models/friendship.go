package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type FriendshipStatus string

const (
	FriendshipStatusPending  FriendshipStatus = "pending"
	FriendshipStatusAccepted FriendshipStatus = "accepted"
	FriendshipStatusBlocked  FriendshipStatus = "blocked"
	FriendshipStatusDeclined FriendshipStatus = "declined"
)

type Friendship struct {
	// Unique identifier for the friendship record.
	ID int64 `db:"id"`
	// ID of the user who sent the friend request.
	RequesterID int64 `db:"requester_id"`
	// ID of the user who received the friend request.
	AddresseeID int64 `db:"addressee_id"`
	// Current status of the friendship, can be "pending", "accepted", "blocked", or "declined".
	Status FriendshipStatus `db:"status"`
	// Timestamp when the friend request was sent.
	CreatedAt time.Time `db:"created_at"`
}

func (f *Friendship) TableName() string {
	return "friendships"
}

func (f *Friendship) Indexes() []db.Index {
	return []db.Index{}
}
