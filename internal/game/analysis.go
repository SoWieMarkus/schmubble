package game

import (
	"context"
	"fmt"
	"sync"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/engine"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// MoveAnalysis compares a move of a finished game with what was possible.
type MoveAnalysis struct {
	// The rack of the player before the move.
	Rack tiles.Rack
	// The placement with the most points, nil when no word could be placed.
	Best *BestMove
}

// BestMove is the placement with the most points in a position.
type BestMove struct {
	Placements []board.TilePlacement
	Score      int
	Words      []Word
}

// finished reports whether the game is over for everybody. A player who
// gave up while the others play on must not see their racks yet.
func (st *state) finished() bool {
	return st.game.State == string(match.GameStateCompleted) || st.game.State == string(match.GameStateAbandoned)
}

// analyzable reports whether AnalyzeMove works for m.
func (st *state) analyzable(m *move) bool {
	return st.finished() && m.row.Rack != "" && m.row.Type != string(match.MoveTypeForfeit)
}

// AnalyzeMove returns the rack and the best placement at the given turn of a
// finished game, for any player of the game.
func (s *Service) AnalyzeMove(ctx context.Context, userID, gameID, turn int64) (*MoveAnalysis, error) {
	st, err := s.repo.load(ctx, s.repo.st.Queries, gameID)
	if err != nil {
		return nil, err
	}
	if p := st.playerByUser(userID); p == nil || p.row.InviteStatus != inviteAccepted {
		return nil, ErrNotAPlayer
	}
	if !st.finished() {
		return nil, ErrNotFinished
	}
	index := -1
	for i, m := range st.moves {
		if m.row.TurnNumber == turn {
			index = i
		}
	}
	if index < 0 {
		return nil, ErrMoveNotFound
	}
	if !st.analyzable(st.moves[index]) {
		return nil, ErrAnalysisUnavailable
	}
	return s.analyses.get(ctx, analysisKey{gameID: gameID, turn: turn}, func() (*MoveAnalysis, error) {
		return st.analyze(index)
	})
}

// analyze solves the position before the move at index.
func (st *state) analyze(index int) (*MoveAnalysis, error) {
	m := st.moves[index]
	rack, err := tiles.DecodeRack(m.row.Rack)
	if err != nil {
		return nil, fmt.Errorf("game %d move %d: %w", st.game.ID, m.row.TurnNumber, err)
	}
	a := &MoveAnalysis{Rack: rack}
	b := st.replay(st.moves[:index])
	results := solver.NewSolver(b, st.lang).Solve(rack.DeepCopy())
	if len(results) == 0 {
		return a, nil
	}
	solver.SortBestFirst(results)
	best := results[0]
	// The words come from the engine, the solver only knows the score.
	result, err := engine.NewProcessor(b, st.lang).Process(best.Placements)
	if err != nil {
		return nil, fmt.Errorf("game %d move %d: evaluate best move: %w", st.game.ID, m.row.TurnNumber, err)
	}
	a.Best = &BestMove{Placements: best.Placements, Score: best.Score, Words: rules.WordsOf(result)}
	return a, nil
}

// analysisCache keeps analyzed moves. The moves of a finished game never
// change, so an entry never goes stale; the cache is only cleared when it
// grows too big. Clients ask for every move of a game, so only a few
// positions are solved at the same time.
type analysisCache struct {
	mu      sync.Mutex
	entries map[analysisKey]*MoveAnalysis
	slots   chan struct{}
}

type analysisKey struct {
	gameID, turn int64
}

const (
	analysisCacheSize   = 2048
	analysisConcurrency = 2
)

func newAnalysisCache() *analysisCache {
	return &analysisCache{
		entries: map[analysisKey]*MoveAnalysis{},
		slots:   make(chan struct{}, analysisConcurrency),
	}
}

func (c *analysisCache) lookup(k analysisKey) *MoveAnalysis {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.entries[k]
}

// get returns the entry of k, computed with solve when it is missing.
func (c *analysisCache) get(ctx context.Context, k analysisKey, solve func() (*MoveAnalysis, error)) (*MoveAnalysis, error) {
	if a := c.lookup(k); a != nil {
		return a, nil
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	// Somebody else may have solved it while this call waited.
	if a := c.lookup(k); a != nil {
		return a, nil
	}
	a, err := solve()
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= analysisCacheSize {
		clear(c.entries)
	}
	c.entries[k] = a
	return a, nil
}
