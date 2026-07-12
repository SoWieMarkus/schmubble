package ws

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/internal/domain/game"
	appws "github.com/SoWieMarkus/schmubble/internal/platform/ws"
)

// Notifier adapts the in-memory hub to the game.Notifier port. It serializes
// domain events to JSON and fans them out to the recipients' connections. This
// keeps the platform hub free of any domain knowledge (it only moves bytes).
type Notifier struct {
	hub    *appws.Hub
	logger *slog.Logger
}

// NewNotifier returns a game.Notifier backed by the given hub.
func NewNotifier(hub *appws.Hub, logger *slog.Logger) *Notifier {
	return &Notifier{hub: hub, logger: logger}
}

// Notify serializes the event and publishes it to the recipients. It never
// blocks and never returns an error, since realtime delivery is best-effort.
func (n *Notifier) Notify(_ context.Context, recipients []int64, event game.Event) {
	if len(recipients) == 0 {
		return
	}
	payload, err := json.Marshal(event)
	if err != nil {
		n.logger.Error("marshal ws event", "error", err, "type", event.Type)
		return
	}
	n.hub.Publish(recipients, payload)
}

// compile-time check that Notifier satisfies the domain port.
var _ game.Notifier = (*Notifier)(nil)
