package schmubble

// Emitted after a game is abandoned
type EventAbandoned struct {
	GameID int64 `json:"gameID"`
}

func (EventAbandoned) Name() string {
	return "schmubble.abandoned"
}

type EventCreated struct {
	GameID    int64 `json:"gameID"`
	CreatorID int64 `json:"creatorID"`
}

func (EventCreated) Name() string {
	return "schmubble.created"
}

type EventInvitationAnswered struct {
	GameID   int64 `json:"gameID"`
	UserID   int64 `json:"userID"`
	Accepted bool  `json:"accepted"`
}

func (EventInvitationAnswered) Name() string {
	return "schmubble.participant.invitation_answered"
}

type EventStarted struct {
	GameID int64
}

func (EventStarted) Name() string {
	return "schmubble.started"
}

type EventNextPlayer struct {
	GameID       int64 `json:"gameID"`
	NextPlayerID int64 `json:"nextPlayerID"`
	IsBot        bool  `json:"isBot"`
}

func (EventNextPlayer) Name() string {
	return "schmubble.next_player"
}
