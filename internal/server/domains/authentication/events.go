package authentication

// Emitted after new user created
type EventUserCreated struct {
	UserID int64 `json:"userID"`
}

func (EventUserCreated) Name() string {
	return "user.created"
}
