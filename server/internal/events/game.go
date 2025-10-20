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
type GameParticipantInvitationAnswered struct {
	GameID        int64
	ParticipantID int64
}

func (GameParticipantInvitationAnswered) Name() string {
	return "game.participant.invitation_answered"
}
