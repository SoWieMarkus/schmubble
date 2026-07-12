package game

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/storage/sqlc"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// loadBoard returns a fresh (empty) board for the given board name. Move
// history is replayed onto it by pkg/schmubble.
func loadBoard(name string) (*board.Board, error) {
	switch name {
	case "default", "":
		return board.Default()
	default:
		return nil, fmt.Errorf("unknown board %q", name)
	}
}

// resolveLanguage returns the embedded language for the given code.
func resolveLanguage(code string) (*language.Language, error) {
	return languages.GetLanguage(language.Code(code))
}

// toAggregate reconstructs a *schmubble.Schmubble from persisted rows. This is
// the single place that bridges storage and the game engine.
func toAggregate(g sqlc.Game, players []sqlc.GamePlayer, moves []sqlc.Move) (*schmubble.Schmubble, error) {
	lang, err := resolveLanguage(g.LanguageCode)
	if err != nil {
		return nil, err
	}

	b, err := loadBoard(g.BoardName)
	if err != nil {
		return nil, err
	}

	bag, err := tiles.DecodeBag(g.Bag)
	if err != nil {
		return nil, fmt.Errorf("decode bag: %w", err)
	}

	gameAdp := &gameAdapter{
		id:                 g.ID,
		bag:                bag,
		board:              b,
		state:              schmubble.GameState(g.State),
		currentPlayerIndex: int(g.CurrentPlayerIndex),
	}

	playerAdps := make([]schmubble.Player, 0, len(players))
	for _, p := range players {
		rackTiles, err := tiles.DecodeTiles(p.Rack)
		if err != nil {
			return nil, fmt.Errorf("decode rack for player %d: %w", p.ID, err)
		}
		playerAdps = append(playerAdps, &playerAdapter{
			id:        p.ID,
			isBot:     p.IsBot,
			rack:      tiles.Rack(rackTiles),
			ready:     p.Ready,
			active:    p.Active,
			turnOrder: int(p.TurnOrder),
			score:     int(p.Score),
		})
	}

	moveAdps := make([]schmubble.Move, 0, len(moves))
	for _, m := range moves {
		moveAdps = append(moveAdps, &moveAdapter{
			moveType:   schmubble.MoveType(m.MoveType),
			payload:    m.Payload,
			turnNumber: int(m.TurnNumber),
		})
	}

	return schmubble.NewSchmubbleGame(gameAdp, playerAdps, moveAdps, lang), nil
}
