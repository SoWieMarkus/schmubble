package events

// Emitted after a game starts
type GameCreated struct {
	GameID    int64
	CreatorID int64
}

func (GameCreated) Name() string {
	return "game.created"
}

// Emitted after a participant answered a game invitation
type GameInvitationAnswered struct {
	GameID   int64
	UserID   int64
	Accepted bool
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
	GameID int64
}

func (GameAbandoned) Name() string {
	return "game.abandoned"
}
