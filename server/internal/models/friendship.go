package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type FriendshipStatus string

const (
	// Friendship request was not yet answered
	FriendshipStatusPending FriendshipStatus = "pending"
	// Friendship request was accepted, the users are now friends
	FriendshipStatusAccepted FriendshipStatus = "accepted"
	// One user has ignored the other user. They are not friends and cannot send requests.
	FriendshipStatusIgnored FriendshipStatus = "ignored"
)

type Friendship struct {
	// ID of the user who sent the friend request.
	RequesterID int64 `db:"requester_id,primarykey"`
	// ID of the user who received the friend request.
	AddresseeID int64 `db:"addressee_id,primarykey"`
	// Current status of the friendship, can be "pending", "accepted", "ignored".
	Status FriendshipStatus `db:"status"`
	// Timestamp when the friend request was sent.
	CreatedAt time.Time `db:"created_at"`
}

func (Friendship) TableName() string {
	return "friendships"
}

func (Friendship) Indexes() []db.Index {
	return []db.Index{}
}
