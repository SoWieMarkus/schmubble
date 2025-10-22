package events

// Emitted after a user is deleted
type UserDeleted struct {
	UserID int64 `json:"userID"`
}

func (UserDeleted) Name() string {
	return "user.deleted"
}

// Emitted after a new user is created
type UserCreated struct {
	UserID int64 `json:"userID"`
}

func (UserCreated) Name() string {
	return "user.created"
}

type UserConnected struct {
	UserID int64 `json:"userID"`
}

func (UserConnected) Name() string {
	return "user.connected"
}

type UserDisconnected struct {
	UserID int64 `json:"userID"`
}

func (UserDisconnected) Name() string {
	return "user.disconnected"
}
