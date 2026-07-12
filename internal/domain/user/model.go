package user

import "time"

// User is the domain representation of an account.
type User struct {
	ID           int64
	Username     string
	PasswordHash string
	Role         string
	CreatedAt    time.Time
}

// Profile is the public-facing player data associated with a user.
type Profile struct {
	UserID      int64
	DisplayName string
	Avatar      string
	Elo         int32
	CreatedAt   time.Time
}
