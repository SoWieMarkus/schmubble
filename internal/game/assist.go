package game

import (
	"context"
	"sync"

	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/match"
)

// AssistResult is the help for the player on turn. Only the fields of the
// assists the game has are set.
type AssistResult struct {
	HasMove   *bool
	BestScore *int
}

// Assist returns the help for userID in a game with assists. It is only
// given on the player's own turn: the rack changes with every move.
func (s *Service) Assist(ctx context.Context, userID, gameID int64) (AssistResult, error) {
	st, err := s.repo.load(ctx, s.repo.st.Queries, gameID)
	if err != nil {
		return AssistResult{}, err
	}
	p := st.playerByUser(userID)
	if p == nil {
		return AssistResult{}, ErrNotAPlayer
	}
	opts := st.assists()
	if !opts.Any() {
		return AssistResult{}, ErrAssistsOff
	}
	if st.game.State != string(match.GameStateInProgress) {
		return AssistResult{}, ErrNotInProgress
	}
	if cur := st.current(); cur == nil || cur.row.ID != p.row.ID {
		return AssistResult{}, ErrNotYourTurn
	}
	key := assistKey{gameID: st.game.ID, version: st.game.Version, playerID: p.row.ID}
	r, ok := s.assists.get(key)
	if !ok {
		r = assist.Evaluate(st.boardWithTiles(), p.rack.DeepCopy(), st.lang)
		s.assists.put(key, r)
	}
	out := AssistResult{}
	if opts.NoMove {
		out.HasMove = &r.HasMove
	}
	if opts.MoveRating {
		out.BestScore = &r.BestScore
	}
	return out, nil
}

func (st *state) assists() assist.Options {
	return assist.Options{
		MoveRating: st.game.AssistMoveRating == 1,
		NoMove:     st.game.AssistNoMove == 1,
	}
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}

// assistCache keeps solved positions. A position is the game at a version
// for one player, so an entry never goes stale; the cache is only cleared
// when it grows too big. The solver takes long enough with jokers that a
// page reload should not run it again.
type assistCache struct {
	mu      sync.Mutex
	entries map[assistKey]assist.Result
}

type assistKey struct {
	gameID, version, playerID int64
}

const assistCacheSize = 1024

func newAssistCache() *assistCache {
	return &assistCache{entries: map[assistKey]assist.Result{}}
}

func (c *assistCache) get(k assistKey) (assist.Result, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	r, ok := c.entries[k]
	return r, ok
}

func (c *assistCache) put(k assistKey, r assist.Result) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= assistCacheSize {
		clear(c.entries)
	}
	c.entries[k] = r
}
