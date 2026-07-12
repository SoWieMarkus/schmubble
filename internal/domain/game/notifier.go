package game

import "context"

// EventType enumerates the realtime notifications pushed to clients. The
// WebSocket layer is a pure notification channel: events tell a client that
// something changed so it can refetch authoritative state via REST.
type EventType string

const (
	EventGameStarted  EventType = "game_started"
	EventPlayerJoined EventType = "player_joined"
	EventMoveApplied  EventType = "move_applied"
	EventGameFinished EventType = "game_finished"
)

// Event is a single realtime notification about a game.
type Event struct {
	Type         EventType `json:"type"`
	GameID       int64     `json:"gameId"`
	TurnNumber   int       `json:"turnNumber,omitempty"`
	NextPlayerID int64     `json:"nextPlayerId,omitempty"`
	UserID       int64     `json:"userId,omitempty"`
}

// Notifier receives game events after a change has been committed. It is
// implemented by the WebSocket hub. The domain depends only on this narrow
// interface (dependency inversion) so the transport layer stays replaceable.
//
// recipients are the user ids that should receive the event; bot players have
// no user id and are skipped. Notify must never block the caller and must not
// return an error that affects the committed transaction.
type Notifier interface {
	Notify(ctx context.Context, recipients []int64, event Event)
}

// noopNotifier is used when no realtime layer is wired in (e.g. tests).
type noopNotifier struct{}

func (noopNotifier) Notify(context.Context, []int64, Event) {}
