package models

import (
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
)

type FriendshipRequest struct {
	// ID of the user who sent the friend request.
	RequesterID int64 `db:"requester_id,primarykey"`
	// ID of the user who received the friend request.
	AddresseeID int64 `db:"addressee_id,primarykey"`
	// Timestamp when the friend request was sent.
	CreatedAt time.Time `db:"created_at"`
}

func (FriendshipRequest) TableName() string {
	return "friendship_requests"
}

func (FriendshipRequest) Indexes() []db.Index {
	return nil
}

type Friendship struct {
	// ID of the user who sent the friend request.
	UserID int64 `db:"user_id,primarykey"`
	// ID of the user who is the friend.
	FriendID int64 `db:"friend_id,primarykey"`
	// // Timestamp when the friend request was sent.
	CreatedAt time.Time `db:"created_at"`
}

func (Friendship) TableName() string {
	return "friendships"
}

func (Friendship) Indexes() []db.Index {
	return nil
}
