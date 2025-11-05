package events

type SchmubbleStarted struct {
	GameID int64
}

func (SchmubbleStarted) Name() string {
	return "schmubble.started"
}
