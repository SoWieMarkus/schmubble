package game

import (
	"context"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/storage/sqlc"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// ApplyBotMove computes and applies a move for the bot whose turn it currently
// is in the given game. It runs in the same locked transaction as human moves,
// so it is safe against concurrent play. If the current player is not an active
// bot (e.g. state changed since the turn was scheduled) it returns
// domain.ErrForbidden and the caller should simply drop the work.
//
// Strategy: run pkg/solver on the bot's rack against the current board and play
// the highest-scoring legal placement. If no placement exists, pass (always
// legal). Notification and any follow-up bot scheduling happen after commit.
func (s *Service) ApplyBotMove(ctx context.Context, gameID int64) (*ApplyResult, error) {
	result, err := s.applyMove(ctx, gameID, func(players []sqlc.GamePlayer) (sqlc.GamePlayer, MoveInput, error) {
		snapshot, err := loadSnapshot(ctx, NewRepository(s.pool), gameID)
		if err != nil {
			return sqlc.GamePlayer{}, MoveInput{}, err
		}
		bot, ok := findCurrentBot(players, int(snapshot.Game.CurrentPlayerIndex))
		if !ok {
			return sqlc.GamePlayer{}, MoveInput{}, domain.ErrForbidden
		}
		input, err := computeBotMove(snapshot, bot)
		if err != nil {
			return sqlc.GamePlayer{}, MoveInput{}, err
		}
		return bot, input, nil
	})
	if err != nil {
		return nil, err
	}
	s.notifyApplied(ctx, gameID, result)
	return result, nil
}

// computeBotMove decides which move the bot should play. It reconstructs the
// board from move history, runs the solver on the bot's rack and returns the
// best-scoring placement, or a pass if no legal placement exists.
func computeBotMove(snapshot *Snapshot, bot sqlc.GamePlayer) (MoveInput, error) {
	lang, err := resolveLanguage(snapshot.Game.LanguageCode)
	if err != nil {
		return MoveInput{}, err
	}
	b, err := boardWithHistory(snapshot.Game.BoardName, snapshot.Moves)
	if err != nil {
		return MoveInput{}, err
	}
	rackTiles, err := tiles.DecodeTiles(bot.Rack)
	if err != nil {
		return MoveInput{}, err
	}

	results := solver.NewSolver(b, lang).Solve(tiles.Rack(rackTiles))
	if best, ok := bestPlacement(results); ok {
		return MoveInput{
			Type:    schmubble.MoveTypePlace,
			Payload: board.EncodeTilePlacements(best.Placements),
		}, nil
	}

	// No legal placement found: pass. A pass is always legal and keeps the game
	// progressing until a player forfeits or the game ends.
	return MoveInput{Type: schmubble.MoveTypePass}, nil
}

// findCurrentBot returns the active bot player whose turn order matches the
// current player index, if any.
func findCurrentBot(players []sqlc.GamePlayer, currentIndex int) (sqlc.GamePlayer, bool) {
	for _, p := range players {
		if int(p.TurnOrder) == currentIndex && p.IsBot && p.Active {
			return p, true
		}
	}
	return sqlc.GamePlayer{}, false
}

// bestPlacement returns the highest-scoring solver result, if any.
func bestPlacement(results []solver.SolverResult) (solver.SolverResult, bool) {
	if len(results) == 0 {
		return solver.SolverResult{}, false
	}
	best := results[0]
	for _, r := range results[1:] {
		if r.Score > best.Score {
			best = r
		}
	}
	return best, true
}

// boardWithHistory returns a board for the given game with all previously
// placed tiles replayed onto it, ready for the solver.
func boardWithHistory(boardName string, moves []sqlc.Move) (*board.Board, error) {
	b, err := loadBoard(boardName)
	if err != nil {
		return nil, err
	}
	for _, m := range moves {
		if schmubble.MoveType(m.MoveType) != schmubble.MoveTypePlace {
			continue
		}
		placements, err := board.DecodeTilePlacements(m.Payload)
		if err != nil {
			return nil, err
		}
		if err := b.SetTile(placements...); err != nil {
			return nil, err
		}
	}
	return b, nil
}
