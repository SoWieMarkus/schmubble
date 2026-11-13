package bot

import (
	"context"
	"errors"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/SoWieMarkus/schmubble/new/internal/domain"
	"github.com/SoWieMarkus/schmubble/new/internal/game"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/metrics"
)

// queueSize bounds the games waiting for a bot. Games that do not fit are
// picked up again by ResumeBots on the next start.
const queueSize = 1024

// Games is the part of the game service the worker needs.
type Games interface {
	BotTurn(ctx context.Context, gameID int64) (*game.BotTurn, error)
	PlayBot(ctx context.Context, turn *game.BotTurn, input game.MoveInput) error
}

// Options tune the worker.
type Options struct {
	// Workers is the number of games thought about at the same time.
	Workers int
	// MinDelay and MaxDelay bound the random pause before a bot moves, so
	// it does not answer instantly. Zero in tests.
	MinDelay, MaxDelay time.Duration
}

// Worker plays the turns of bots in the background.
type Worker struct {
	games   Games
	metrics *metrics.Metrics
	opts    Options
	jobs    chan int64

	mu     sync.Mutex
	queued map[int64]bool
	rngMu  sync.Mutex
	rng    *rand.Rand
}

func NewWorker(games Games, m *metrics.Metrics, opts Options) *Worker {
	if opts.Workers < 1 {
		opts.Workers = 1
	}
	return &Worker{
		games:   games,
		metrics: m,
		opts:    opts,
		jobs:    make(chan int64, queueSize),
		queued:  map[int64]bool{},
		rng:     rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())), //nolint:gosec // bots do not need secure randomness
	}
}

// Schedule queues a game in which a bot is on turn. Scheduling a game that
// is already queued does nothing.
func (w *Worker) Schedule(gameID int64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.queued[gameID] {
		return
	}
	select {
	case w.jobs <- gameID:
		w.queued[gameID] = true
	default:
		slog.Warn("bot queue is full, game will resume on next start", "game_id", gameID)
	}
}

// Run processes queued games until ctx ends.
func (w *Worker) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	for range w.opts.Workers {
		wg.Go(func() {
			for {
				select {
				case <-ctx.Done():
					return
				case id := <-w.jobs:
					w.mu.Lock()
					delete(w.queued, id)
					w.mu.Unlock()
					if !w.sleep(ctx) {
						return
					}
					w.handle(ctx, id)
				}
			}
		})
	}
	wg.Wait()
	return nil
}

func (w *Worker) sleep(ctx context.Context) bool {
	d := w.opts.MinDelay
	if spread := w.opts.MaxDelay - w.opts.MinDelay; spread > 0 {
		w.rngMu.Lock()
		d += time.Duration(w.rng.Int64N(int64(spread)))
		w.rngMu.Unlock()
	}
	if d <= 0 {
		return ctx.Err() == nil
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-t.C:
		return true
	}
}

// handle plays one turn. The game service schedules the game again when
// the next player is a bot as well.
func (w *Worker) handle(ctx context.Context, gameID int64) {
	if err := w.PlayTurn(ctx, gameID); err != nil && ctx.Err() == nil {
		slog.ErrorContext(ctx, "bot turn failed", "game_id", gameID, "error", err)
	}
}

// PlayTurn plays the turn of the bot on move in gameID, if any.
func (w *Worker) PlayTurn(ctx context.Context, gameID int64) error {
	turn, err := w.games.BotTurn(ctx, gameID)
	if err != nil || turn == nil {
		return err
	}
	start := time.Now()
	w.rngMu.Lock()
	seed := w.rng.Uint64()
	w.rngMu.Unlock()
	input := Decide(turn, rand.New(rand.NewPCG(seed, uint64(gameID)))) //nolint:gosec // see NewWorker
	w.metrics.BotThinking(string(turn.Level), time.Since(start))

	err = w.games.PlayBot(ctx, turn, input)
	var invalid *domain.InvalidMove
	switch {
	case errors.Is(err, domain.ErrGameChanged):
		// Somebody forfeited or the game ended while the bot was thinking.
		w.Schedule(gameID)
		return nil
	case errors.As(err, &invalid) || errors.Is(err, domain.ErrExchangeNotPossible):
		slog.WarnContext(ctx, "bot chose an invalid move, passing", "game_id", gameID, "error", err)
		return w.games.PlayBot(ctx, turn, pass())
	}
	return err
}
