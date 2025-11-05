package events

// Emitted after new user created
type UserCreated struct {
	UserID int64 `json:"userID"`
}

func (UserCreated) Name() string {
	return "user.created"
}
