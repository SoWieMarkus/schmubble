package events

// Emitted after client disconnects from websocket
type ClientDisconnected struct {
	UserID int64 `json:"userID"`
}

func (ClientDisconnected) Name() string {
	return "websocket.client.disconnected"
}
