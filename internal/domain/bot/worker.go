package bot

import (
	"context"
	"errors"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/domain/game"
)

// Mover applies a computed move for the bot whose turn it currently is in a
// game. It is implemented by the game service.
type Mover interface {
	ApplyBotMove(ctx context.Context, gameID int64) (*game.ApplyResult, error)
}

// Worker drives bot turns asynchronously. Human and bot moves both schedule a
// game id here when the next player is a bot; the worker computes and applies
// the bot move via the game service. Because a bot move may hand the turn to
// another bot, the worker re-schedules the same game until a human is up or the
// game ends.
//
// The queue is bounded and non-blocking: if it is full, a schedule request is
// dropped. That is safe because the turn is durable in the database — the bot
// will be scheduled again on the next event, and a periodic sweep (future work)
// can recover any stragglers.
type Worker struct {
	mover  Mover
	logger *slog.Logger
	queue  chan int64
	done   chan struct{}
}

// NewWorker creates a bot worker with the given queue capacity.
func NewWorker(mover Mover, logger *slog.Logger, queueSize int) *Worker {
	if queueSize <= 0 {
		queueSize = 256
	}
	return &Worker{
		mover:  mover,
		logger: logger,
		queue:  make(chan int64, queueSize),
		done:   make(chan struct{}),
	}
}

// Schedule enqueues a game for a bot turn. It never blocks: if the queue is
// full the request is dropped (the turn remains durable in the DB).
func (w *Worker) Schedule(gameID int64) {
	select {
	case w.queue <- gameID:
	default:
		w.logger.Warn("bot queue full, dropping schedule", "gameId", gameID)
	}
}

// Run drains the queue until ctx is cancelled. It processes one game at a time;
// bot moves are cheap relative to solver cost, and serial processing keeps the
// implementation simple and avoids hammering the database.
func (w *Worker) Run(ctx context.Context) {
	defer close(w.done)
	for {
		select {
		case <-ctx.Done():
			return
		case gameID := <-w.queue:
			w.process(ctx, gameID)
		}
	}
}

// Wait blocks until the worker's Run loop has exited (after its context is
// cancelled). It is used during graceful shutdown to avoid leaking the
// goroutine.
func (w *Worker) Wait() {
	<-w.done
}

// process applies a single bot move. Follow-up bot turns are scheduled by the
// game service after commit (via the BotTrigger), so this method does not loop.
func (w *Worker) process(ctx context.Context, gameID int64) {
	_, err := w.mover.ApplyBotMove(ctx, gameID)
	if err == nil {
		return
	}
	// A turn that is no longer the bot's (state changed since scheduling) is
	// expected and harmless; anything else is logged for diagnostics.
	if errors.Is(err, domain.ErrForbidden) || errors.Is(err, domain.ErrConflict) {
		w.logger.Debug("skipping stale bot turn", "gameId", gameID, "reason", err)
		return
	}
	w.logger.Error("bot move failed", "gameId", gameID, "error", err)
}

// compile-time check that Worker satisfies the game.BotTrigger port.
var _ game.BotTrigger = (*Worker)(nil)
