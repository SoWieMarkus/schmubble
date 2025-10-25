package events

// Emitted after a game starts
type GameCreated struct {
	GameID    int64 `json:"gameID"`
	CreatorID int64 `json:"creatorID"`
}

func (GameCreated) Name() string {
	return "game.created"
}

// Emitted after a participant answered a game invitation
type GameInvitationAnswered struct {
	GameID   int64 `json:"gameID"`
	UserID   int64 `json:"userID"`
	Accepted bool  `json:"accepted"`
}

func (GameInvitationAnswered) Name() string {
	return "game.participant.invitation_answered"
}

type GameStarted struct {
	GameID int64
}

func (GameStarted) Name() string {
	return "game.started"
}

type GameAbandoned struct {
	GameID int64 `json:"gameID"`
}

func (GameAbandoned) Name() string {
	return "game.abandoned"
}

type GameNextPlayer struct {
	GameID       int64 `json:"gameID"`
	NextPlayerID int64 `json:"nextPlayerID"`
	IsBot        bool  `json:"isBot"`
}

func (GameNextPlayer) Name() string {
	return "game.next_player"
}
