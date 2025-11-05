package events

// Emitted after a game is created
type SchmubbleCreated struct {
	GameID    int64 `json:"gameID"`
	CreatorID int64 `json:"creatorID"`
}

func (SchmubbleCreated) Name() string {
	return "schmubble.created"
}
