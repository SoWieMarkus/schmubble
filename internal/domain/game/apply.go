package game

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/platform/database"
	"github.com/SoWieMarkus/schmubble/internal/storage/sqlc"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
)

// MoveInput is a validated request to apply a move on behalf of a player.
type MoveInput struct {
	Type    schmubble.MoveType
	Payload string
}

// ApplyResult reports the outcome of applying a move.
type ApplyResult struct {
	Snapshot     *Snapshot
	NextPlayerID int64
	TurnNumber   int
	Finished     bool
}

// ApplyMove applies a move for the given user in a single serialized
// transaction: it locks the game row (SELECT ... FOR UPDATE), reconstructs the
// aggregate, applies the move via pkg/schmubble, checks for game end, advances
// to the next player and persists everything atomically.
func (s *Service) ApplyMove(ctx context.Context, gameID, userID int64, input MoveInput) (*ApplyResult, error) {
	result, err := s.applyMove(ctx, gameID, func(players []sqlc.GamePlayer) (sqlc.GamePlayer, MoveInput, error) {
		actingPlayer, ok := findPlayerByUser(players, userID)
		if !ok {
			return sqlc.GamePlayer{}, MoveInput{}, domain.ErrForbidden
		}
		return actingPlayer, input, nil
	})
	if err != nil {
		return nil, err
	}
	s.notifyApplied(ctx, gameID, result)
	return result, nil
}

// resolveMove selects the acting player and the move to apply given the current
// player rows. It runs inside the locking transaction so bot strategies can
// inspect committed state (rack, board) before deciding.
type resolveMove func(players []sqlc.GamePlayer) (sqlc.GamePlayer, MoveInput, error)

// applyMove is the shared core: it locks the game row, reconstructs the
// aggregate, resolves the acting player + move, applies it via pkg/schmubble,
// persists everything atomically and returns the result. Notification happens
// in the caller after the transaction commits.
func (s *Service) applyMove(ctx context.Context, gameID int64, resolve resolveMove) (*ApplyResult, error) {
	var result *ApplyResult
	err := database.RunInTx(ctx, s.pool, func(tx pgx.Tx) error {
		r := NewRepository(tx)

		g, err := r.GetGameForUpdate(ctx, gameID)
		if err != nil {
			return err
		}
		players, err := r.ListGamePlayers(ctx, gameID)
		if err != nil {
			return err
		}
		moves, err := r.ListMoves(ctx, gameID)
		if err != nil {
			return err
		}

		actingPlayer, input, err := resolve(players)
		if err != nil {
			return err
		}

		agg, err := toAggregate(g, players, moves)
		if err != nil {
			return err
		}

		move := &moveAdapter{moveType: input.Type, payload: input.Payload}
		if err := agg.ApplyMove(actingPlayer.ID, actingPlayer.IsBot, move); err != nil {
			return mapEngineError(err)
		}

		// Persist the move using the turn number assigned by the engine.
		if _, err := r.CreateMove(ctx, sqlc.CreateMoveParams{
			GameID:     gameID,
			PlayerID:   actingPlayer.ID,
			TurnNumber: int32(move.GetTurnNumber()),
			MoveType:   string(move.GetType()),
			Payload:    move.GetPayload(),
		}); err != nil {
			return err
		}

		// Attempt to finish; if not finished, advance to the next player.
		_ = agg.Finish()
		finished := agg.Game.GetState() == schmubble.GameStateCompleted
		if !finished {
			agg.Next()
		}

		if err := persistAggregate(ctx, r, agg); err != nil {
			return err
		}

		snapshot, err := loadSnapshot(ctx, r, gameID)
		if err != nil {
			return err
		}

		nextPlayerID := int64(0)
		if !finished {
			if next, ok := findPlayerByTurnOrder(snapshot.Players, agg.Game.GetCurrentPlayerIndex()); ok {
				nextPlayerID = next.ID
			}
		}

		result = &ApplyResult{
			Snapshot:     snapshot,
			NextPlayerID: nextPlayerID,
			TurnNumber:   move.GetTurnNumber(),
			Finished:     finished,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// notifyApplied pushes realtime events after a move has been committed. The DB
// is the source of truth; the push is only an optimization, so notification
// failures never affect the result. If the next player is a bot, it schedules
// the bot to move via the injected trigger.
func (s *Service) notifyApplied(ctx context.Context, gameID int64, result *ApplyResult) {
	recipients := humanRecipients(result.Snapshot.Players)
	s.notifier.Notify(ctx, recipients, Event{
		Type:         EventMoveApplied,
		GameID:       gameID,
		TurnNumber:   result.TurnNumber,
		NextPlayerID: result.NextPlayerID,
	})
	if result.Finished {
		s.notifier.Notify(ctx, recipients, Event{
			Type:   EventGameFinished,
			GameID: gameID,
		})
		return
	}
	// Hand off to the bot worker if the next player is a bot.
	if nextIsBot(result.Snapshot.Players, result.NextPlayerID) {
		s.botTrigger.Schedule(gameID)
	}
}

// nextIsBot reports whether the player with the given id is a bot.
func nextIsBot(players []sqlc.GamePlayer, playerID int64) bool {
	for _, p := range players {
		if p.ID == playerID {
			return p.IsBot
		}
	}
	return false
}

// Validate checks whether a set of tile placements would form a legal move,
// returning the resulting words and score without mutating any state.
func (s *Service) Validate(ctx context.Context, gameID int64, placements []board.TilePlacement) (*board.Result, error) {
	r := NewRepository(s.pool)
	snapshot, err := loadSnapshot(ctx, r, gameID)
	if err != nil {
		return nil, err
	}
	agg, err := toAggregate(snapshot.Game, snapshot.Players, snapshot.Moves)
	if err != nil {
		return nil, err
	}
	res, err := agg.Validate(placements)
	if err != nil {
		return nil, mapEngineError(err)
	}
	return res, nil
}

func findPlayerByUser(players []sqlc.GamePlayer, userID int64) (sqlc.GamePlayer, bool) {
	for _, p := range players {
		if p.UserID != nil && *p.UserID == userID {
			return p, true
		}
	}
	return sqlc.GamePlayer{}, false
}

func findPlayerByTurnOrder(players []sqlc.GamePlayer, turnOrder int) (sqlc.GamePlayer, bool) {
	for _, p := range players {
		if int(p.TurnOrder) == turnOrder {
			return p, true
		}
	}
	return sqlc.GamePlayer{}, false
}

// mapEngineError translates pkg/schmubble validation errors into domain errors.
// The engine's errors are user-facing rule violations, so they map to 400/409.
func mapEngineError(err error) error {
	if err == nil {
		return nil
	}
	switch err {
	case schmubble.ErrNotPlayersTurn:
		return domain.ErrForbidden
	case schmubble.ErrInvalidState:
		return domain.ErrConflict
	default:
		// Placement/word/exchange rule violations are invalid input.
		return &EngineError{err: err}
	}
}

// EngineError wraps a rule violation from the game engine. It maps to a 400
// with the underlying message so clients learn why a move was rejected.
type EngineError struct{ err error }

func (e *EngineError) Error() string { return e.err.Error() }
func (e *EngineError) Unwrap() error { return e.err }
func (e *EngineError) Is(target error) bool {
	return target == domain.ErrInvalidInput
}
