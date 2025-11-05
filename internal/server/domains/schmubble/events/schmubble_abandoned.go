package events

// Emitted after a game is abandoned
type SchmubbleAbandoned struct {
	GameID int64 `json:"gameID"`
}

func (SchmubbleAbandoned) Name() string {
	return "schmubble.abandoned"
}
