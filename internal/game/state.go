package game

// This file holds the loaded state of one game and adapts it to the
// interfaces of pkg/match, which runs the actual rules.

import (
	"fmt"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/user"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/bot"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// BotLevel is the strength of a bot player.
type BotLevel = bot.Level

const (
	BotEasy   = bot.Easy
	BotMedium = bot.Medium
	BotHard   = bot.Hard
	BotExpert = bot.Expert
)

const (
	invitePending  = "pending"
	inviteAccepted = "accepted"
	inviteDeclined = "declined"
)

// state is one game with its players and moves, loaded inside a transaction.
// The schmubble adapters below mutate it, save writes it back.
type state struct {
	game    store.Game
	lang    *language.Language
	bag     tiles.Bag
	players []*player
	moves   []*move
	// Moves added while handling the current request.
	newMoves []*move
}

type player struct {
	row  store.GamePlayer
	rack tiles.Rack
	// Account of a human player, nil for bots and deleted accounts.
	user *user.User
}

type move struct {
	row   store.Move
	words []Word
}

func (p *player) isBot() bool { return p.row.BotLevel != nil }

func (p *player) userID() int64 {
	if p.row.UserID == nil {
		return 0
	}
	return *p.row.UserID
}

func (p *player) botLevel() BotLevel {
	if p.row.BotLevel == nil {
		return ""
	}
	return BotLevel(*p.row.BotLevel)
}

func (p *player) active() bool { return p.row.Active == 1 }

func (st *state) playerByUser(userID int64) *player {
	for _, p := range st.players {
		if p.row.UserID != nil && *p.row.UserID == userID {
			return p
		}
	}
	return nil
}

func (st *state) playerByID(id int64) *player {
	for _, p := range st.players {
		if p.row.ID == id {
			return p
		}
	}
	return nil
}

// current returns the player on turn while the game is in progress.
func (st *state) current() *player {
	if st.game.State != string(match.GameStateInProgress) {
		return nil
	}
	for _, p := range st.players {
		if p.row.TurnOrder == st.game.CurrentTurnOrder {
			return p
		}
	}
	return nil
}

// humanUserIDs lists the accounts taking part, for notifications.
func (st *state) humanUserIDs() []int64 {
	ids := []int64{}
	for _, p := range st.players {
		if id := p.userID(); id != 0 {
			ids = append(ids, id)
		}
	}
	return ids
}

// layout parses the empty board of the game.
func (st *state) layout() *board.Board {
	b, err := board.FromString(st.game.Board)
	if err != nil {
		panic(fmt.Sprintf("game %d has an invalid board: %v", st.game.ID, err))
	}
	return b
}

// boardWithTiles returns the board with every tile placed so far.
func (st *state) boardWithTiles() *board.Board {
	return st.replay(st.allMoves())
}

// replay places the tiles of moves on the empty board.
func (st *state) replay(moves []*move) *board.Board {
	b := st.layout()
	for _, m := range moves {
		if m.row.Type != string(match.MoveTypePlace) {
			continue
		}
		placements, err := board.DecodeTilePlacements(m.row.Payload)
		if err != nil {
			panic(fmt.Sprintf("game %d move %d has an invalid payload: %v", st.game.ID, m.row.TurnNumber, err))
		}
		if err := b.SetTile(placements...); err != nil {
			panic(fmt.Sprintf("game %d move %d cannot be replayed: %v", st.game.ID, m.row.TurnNumber, err))
		}
	}
	return b
}

func (st *state) allMoves() []*move {
	return append(append([]*move{}, st.moves...), st.newMoves...)
}

// engine wraps the state into the rule engine of pkg/match.
func (st *state) engine() *match.Match {
	players := make([]match.Player, len(st.players))
	for i, p := range st.players {
		players[i] = &playerAdapter{p}
	}
	moves := make([]match.Move, 0, len(st.moves)+len(st.newMoves))
	for _, m := range st.allMoves() {
		moves = append(moves, &moveAdapter{m})
	}
	return match.New(&gameAdapter{st}, players, moves, st.lang)
}

// addMove creates a move the engine will append and number. Create the
// engine before calling it: an engine built afterwards already counts the
// move and numbers it one too high. The move records the rack of p, so add
// it before the engine takes and draws tiles.
func (st *state) addMove(p *player, t match.MoveType, payload string, now time.Time) *move {
	m := &move{row: store.Move{
		GameID:       st.game.ID,
		GamePlayerID: p.row.ID,
		Type:         string(t),
		Payload:      payload,
		Rack:         p.rack.Encode(),
		CreatedAt:    now,
	}, words: []Word{}}
	st.newMoves = append(st.newMoves, m)
	return m
}

type gameAdapter struct{ st *state }

func (g *gameAdapter) GetID() int64           { return g.st.game.ID }
func (g *gameAdapter) GetBag() tiles.Bag      { return g.st.bag }
func (g *gameAdapter) SetBag(bag tiles.Bag)   { g.st.bag = bag }
func (g *gameAdapter) GetBoard() *board.Board { return g.st.layout() } // fresh copy, the engine places tiles on it
func (g *gameAdapter) GetState() match.GameState {
	return match.GameState(g.st.game.State)
}
func (g *gameAdapter) SetState(s match.GameState)  { g.st.game.State = string(s) }
func (g *gameAdapter) GetCurrentPlayerIndex() int  { return int(g.st.game.CurrentTurnOrder) }
func (g *gameAdapter) SetCurrentPlayerIndex(i int) { g.st.game.CurrentTurnOrder = int64(i) }

type playerAdapter struct{ p *player }

func (a *playerAdapter) GetID() int64            { return a.p.row.ID }
func (a *playerAdapter) IsBot() bool             { return a.p.isBot() }
func (a *playerAdapter) GetRack() tiles.Rack     { return a.p.rack }
func (a *playerAdapter) SetRack(rack tiles.Rack) { a.p.rack = rack }
func (a *playerAdapter) Pending() bool           { return a.p.row.InviteStatus == invitePending }
func (a *playerAdapter) Ready() bool             { return a.p.row.InviteStatus == inviteAccepted }
func (a *playerAdapter) IsActive() bool          { return a.p.active() }
func (a *playerAdapter) Forfeit()                { a.p.row.Active = 0 }
func (a *playerAdapter) GetTurnOrder() int       { return int(a.p.row.TurnOrder) }
func (a *playerAdapter) SetTurnOrder(order int)  { a.p.row.TurnOrder = int64(order) }
func (a *playerAdapter) GetScore() int           { return int(a.p.row.Score) }
func (a *playerAdapter) AddScore(points int)     { a.p.row.Score += int64(points) }

type moveAdapter struct{ m *move }

func (a *moveAdapter) GetType() match.MoveType { return match.MoveType(a.m.row.Type) }
func (a *moveAdapter) GetPayload() string      { return a.m.row.Payload }
func (a *moveAdapter) GetTurnNumber() int      { return int(a.m.row.TurnNumber) }
func (a *moveAdapter) SetTurnNumber(n int)     { a.m.row.TurnNumber = int64(n) }

// forfeitAt is when the game is forfeited for the human on turn, see
// TurnTimeout. Nil when nobody is on turn or a bot is.
func (st *state) forfeitAt() *time.Time {
	cur := st.current()
	if cur == nil || cur.isBot() || !cur.active() || st.game.TurnStartedAt == nil {
		return nil
	}
	t := st.game.TurnStartedAt.Add(TurnTimeout)
	return &t
}

// timedOut tells whether the server forfeited m because the turn timed out.
func (m *move) timedOut() bool {
	return m.row.Type == string(match.MoveTypeForfeit) && m.row.Payload == timeoutPayload
}
