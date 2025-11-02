package events

type SchmubbleNextPlayer struct {
	GameID       int64 `json:"gameID"`
	NextPlayerID int64 `json:"nextPlayerID"`
	IsBot        bool  `json:"isBot"`
}

func (SchmubbleNextPlayer) Name() string {
	return "schmubble.next_player"
}
