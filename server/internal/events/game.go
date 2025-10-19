package events

// Emitted after a game starts
type GameStarted struct {
	GameID int64
}

func (GameStarted) Name() string {
	return "game.started"
}

// Emitted after a game ends
type GameEnded struct {
	GameID int64
}

func (GameEnded) Name() string {
	return "game.ended"
}
