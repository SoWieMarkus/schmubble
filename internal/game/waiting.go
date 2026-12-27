package game

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	"github.com/SoWieMarkus/schmubble/pkg/match"
)

// WaitingTurn is a game that waits for the move of a human.
type WaitingTurn struct {
	GameID int64
	// The user on turn.
	UserID int64
	// The latest move of another player, nil when nobody moved yet.
	Last *LastMove
}

// LastMove is what another player did.
type LastMove struct {
	// Name of the player, empty when the account was deleted.
	Player string
	Type   match.MoveType
	// Main word and score of a place move.
	Word  string
	Score int
}

// TakeWaitingTurns returns the turns humans have not played for minWait.
// Every turn is returned only once, so callers can notify the player without
// remembering anything. Games without a second human are left out: bots move
// within seconds, while the player is still looking.
func (s *Service) TakeWaitingTurns(ctx context.Context, minWait time.Duration) ([]WaitingTurn, error) {
	cutoff := s.now().Add(-minWait)
	ids, err := s.repo.st.TakeWaitingTurns(ctx, &cutoff)
	if err != nil {
		return nil, fmt.Errorf("take waiting turns: %w", err)
	}
	turns := []WaitingTurn{}
	var errs []error
	for _, id := range ids {
		st, err := s.repo.load(ctx, s.repo.st.Queries, id)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if turn, ok := st.waitingTurn(); ok {
			turns = append(turns, turn)
		}
	}
	return turns, errors.Join(errs...)
}

func (st *state) waitingTurn() (WaitingTurn, bool) {
	cur := st.current()
	if cur == nil || cur.user == nil || !cur.active() {
		return WaitingTurn{}, false
	}
	humans := 0
	for _, p := range st.players {
		if !p.isBot() && p.row.InviteStatus == inviteAccepted {
			humans++
		}
	}
	if humans < 2 {
		return WaitingTurn{}, false
	}
	turn := WaitingTurn{GameID: st.game.ID, UserID: cur.user.ID}
	if len(st.moves) == 0 {
		return turn, true
	}
	m := st.moves[len(st.moves)-1]
	p := st.playerByID(m.row.GamePlayerID)
	if p == nil || p == cur {
		return turn, true
	}
	last := &LastMove{Player: st.playerName(p), Type: match.MoveType(m.row.Type), Score: int(m.row.Score)}
	if len(m.words) > 0 {
		last.Word = m.words[0].Word
	}
	turn.Last = last
	return turn, true
}

// playerName is the display name of a player, empty when it is unknown.
func (st *state) playerName(p *player) string {
	if p.user != nil {
		return p.user.DisplayName
	}
	if p.row.BotID != nil {
		if b, ok := bots.Get(*p.row.BotID); ok {
			return b.For(st.game.Language).Name
		}
	}
	return ""
}

// WaitingInvite is an invitation to a game that was not answered yet.
type WaitingInvite struct {
	GameID int64
	// The invited user.
	UserID int64
	// Name of the player who invited them, empty when the account was deleted.
	From string
	Mode match.Mode
}

// TakeWaitingInvites returns the invitations nobody answered for minWait,
// each only once, like TakeWaitingTurns.
func (s *Service) TakeWaitingInvites(ctx context.Context, minWait time.Duration) ([]WaitingInvite, error) {
	rows, err := s.repo.st.TakeWaitingInvites(ctx, s.now().Add(-minWait))
	if err != nil {
		return nil, fmt.Errorf("take waiting invites: %w", err)
	}
	invites := []WaitingInvite{}
	var errs []error
	for _, row := range rows {
		st, err := s.repo.load(ctx, s.repo.st.Queries, row.GameID)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		// The first seat belongs to the creator.
		if p := st.playerByID(row.ID); p != nil && p.user != nil {
			invites = append(invites, WaitingInvite{GameID: row.GameID, UserID: p.user.ID, From: st.playerName(st.players[0]), Mode: st.mode()})
		}
	}
	return invites, errors.Join(errs...)
}
