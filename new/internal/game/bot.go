package game

import (
	"context"
	"time"

	"github.com/SoWieMarkus/schmubble/new/internal/domain"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// BotTurn is everything a bot needs to choose its move. It is a snapshot:
// the bot thinks outside of any transaction and PlayBot checks that the game
// did not change meanwhile.
type BotTurn struct {
	GameID   int64
	Version  int64
	PlayerID int64
	Level    BotLevel
	Board    *board.Board
	Rack     tiles.Rack
	Language *language.Language
	BagCount int
}

// BotTurn returns the turn of the bot that is on move, nil when no bot is.
func (s *Service) BotTurn(ctx context.Context, gameID int64) (*BotTurn, error) {
	st, err := s.repo.load(ctx, s.repo.st.Queries, gameID)
	if err != nil {
		return nil, err
	}
	cur := st.current()
	if cur == nil || !cur.isBot() {
		return nil, nil
	}
	return &BotTurn{
		GameID:   st.game.ID,
		Version:  st.game.Version,
		PlayerID: cur.row.ID,
		Level:    cur.botLevel(),
		Board:    st.boardWithTiles(),
		Rack:     cur.rack.DeepCopy(),
		Language: st.lang,
		BagCount: len(st.bag),
	}, nil
}

// PlayBot makes the move a bot chose for turn.
func (s *Service) PlayBot(ctx context.Context, turn *BotTurn, input MoveInput) error {
	return s.change(ctx, turn.GameID, func(st *state, now time.Time) (Event, error) {
		if st.game.Version != turn.Version {
			return Event{}, domain.ErrGameChanged
		}
		p := st.playerByID(turn.PlayerID)
		if p == nil || !p.isBot() {
			return Event{}, domain.ErrNotAPlayer
		}
		if err := s.apply(st, p, input, now); err != nil {
			return Event{}, err
		}
		return Event{Kind: EventMove, ActorPlayerID: p.row.ID}, nil
	})
}
