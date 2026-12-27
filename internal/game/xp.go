package game

import (
	"context"
	"fmt"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/progress"
)

// mode is how long the game takes.
func (st *state) mode() match.Mode {
	return match.Mode(st.game.Mode)
}

// assisted tells whether any assist was turned on for the game.
func (st *state) assisted() bool {
	return st.game.AssistMoveRating != 0 || st.game.AssistNoMove != 0
}

// bingos counts the moves of p that placed all tiles of a full rack.
func (st *state) bingos(p *player) int {
	n := 0
	for _, m := range st.allMoves() {
		if m.row.GamePlayerID != p.row.ID || m.row.Type != string(match.MoveTypePlace) {
			continue
		}
		placements, err := board.DecodeTilePlacements(m.row.Payload)
		if err == nil && len(placements) == board.BingoTileCount {
			n++
		}
	}
	return n
}

// awardXP pays every human player of a completed game the XP of the game
// (progress.GameXP), once per seat. Other games are left alone.
func awardXP(ctx context.Context, q *store.Queries, st *state) error {
	if st.game.State != string(match.GameStateCompleted) {
		return nil
	}
	for _, p := range st.players {
		if p.row.UserID == nil || p.row.InviteStatus != inviteAccepted || p.row.XpEarned != nil {
			continue
		}
		var opponents []progress.Opponent
		for _, o := range st.players {
			if o != p && o.row.InviteStatus == inviteAccepted {
				opponents = append(opponents, progress.Opponent{BotLevel: string(o.botLevel())})
			}
		}
		xp := int64(progress.GameXP(st.mode(), p.row.Won == 1, p.active(), opponents, st.bingos(p), st.assisted()))
		n, err := q.AwardGamePlayerXP(ctx, store.AwardGamePlayerXPParams{Xp: &xp, ID: p.row.ID})
		if err != nil {
			return fmt.Errorf("award game xp: %w", err)
		}
		if n == 0 {
			continue
		}
		p.row.XpEarned = &xp
		if xp > 0 {
			if err := q.AddUserXP(ctx, store.AddUserXPParams{Amount: xp, ID: *p.row.UserID}); err != nil {
				return fmt.Errorf("add xp: %w", err)
			}
		}
	}
	return nil
}

// backfillBatch is how many games BackfillXP looks up at once.
const backfillBatch = 100

// BackfillXP pays out XP once for every game completed before XP existed.
// It is safe to run on every start. It returns how many games it paid out.
func (s *Service) BackfillXP(ctx context.Context) (int, error) {
	total := 0
	for {
		ids, err := s.repo.st.ListGamesWithUnpaidXP(ctx, backfillBatch)
		if err != nil {
			return total, fmt.Errorf("list games with unpaid xp: %w", err)
		}
		for _, id := range ids {
			err := s.repo.inTx(ctx, func(q *store.Queries) error {
				st, err := s.repo.load(ctx, q, id)
				if err != nil {
					return err
				}
				return awardXP(ctx, q, st)
			})
			if err != nil {
				return total, fmt.Errorf("pay out xp for game %d: %w", id, err)
			}
		}
		total += len(ids)
		if len(ids) < backfillBatch {
			return total, nil
		}
	}
}
