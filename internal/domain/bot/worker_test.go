package bot

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/domain/game"
)

type fakeMover struct {
	mu      sync.Mutex
	calls   []int64
	err     error
	invoked chan struct{}
}

func (f *fakeMover) ApplyBotMove(_ context.Context, gameID int64) (*game.ApplyResult, error) {
	f.mu.Lock()
	f.calls = append(f.calls, gameID)
	f.mu.Unlock()
	if f.invoked != nil {
		f.invoked <- struct{}{}
	}
	return &game.ApplyResult{}, f.err
}

func quietLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestWorkerProcessesScheduledGame(t *testing.T) {
	mover := &fakeMover{invoked: make(chan struct{}, 1)}
	w := NewWorker(mover, quietLogger(), 4)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go w.Run(ctx)

	w.Schedule(42)

	select {
	case <-mover.invoked:
	case <-time.After(time.Second):
		t.Fatal("worker did not process scheduled game")
	}

	mover.mu.Lock()
	defer mover.mu.Unlock()
	if len(mover.calls) != 1 || mover.calls[0] != 42 {
		t.Fatalf("expected one call for game 42, got %v", mover.calls)
	}
}

func TestScheduleNeverBlocksWhenFull(t *testing.T) {
	// No Run(): the queue never drains, so it fills and then drops silently.
	w := NewWorker(&fakeMover{}, quietLogger(), 2)
	done := make(chan struct{})
	go func() {
		for i := 0; i < 100; i++ {
			w.Schedule(int64(i))
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Schedule blocked when queue was full")
	}
}

func TestWorkerSwallowsStaleErrors(t *testing.T) {
	mover := &fakeMover{invoked: make(chan struct{}, 1), err: domain.ErrForbidden}
	w := NewWorker(mover, quietLogger(), 4)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go w.Run(ctx)

	w.Schedule(1)
	select {
	case <-mover.invoked:
	case <-time.After(time.Second):
		t.Fatal("worker did not process game")
	}
	// No panic / no crash: reaching here means the stale error was handled.
}
