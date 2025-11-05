package events

// Emitted after a client successfully connects via websocket
type ClientConnected struct {
	UserID int64 `json:"userID"`
}

func (ClientConnected) Name() string {
	return "websocket.client.connected"
}
