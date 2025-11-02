package events

// Emitted after a participant answered a game invitation
type SchmubbleInvitationAnswered struct {
	GameID   int64 `json:"gameID"`
	UserID   int64 `json:"userID"`
	Accepted bool  `json:"accepted"`
}

func (SchmubbleInvitationAnswered) Name() string {
	return "schmubble.participant.invitation_answered"
}
