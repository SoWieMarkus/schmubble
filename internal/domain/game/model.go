package game

import (
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// gameAdapter implements schmubble.Game backed by a DB row. The board is loaded
// fresh (empty) from the board definition; pkg/schmubble replays moves onto it.
type gameAdapter struct {
	id                 int64
	bag                tiles.Bag
	board              *board.Board
	state              schmubble.GameState
	currentPlayerIndex int
}

func (g *gameAdapter) GetID() int64                    { return g.id }
func (g *gameAdapter) GetBag() tiles.Bag               { return g.bag }
func (g *gameAdapter) SetBag(bag tiles.Bag)            { g.bag = bag }
func (g *gameAdapter) GetBoard() *board.Board          { return g.board }
func (g *gameAdapter) GetState() schmubble.GameState   { return g.state }
func (g *gameAdapter) SetState(s schmubble.GameState)  { g.state = s }
func (g *gameAdapter) GetCurrentPlayerIndex() int      { return g.currentPlayerIndex }
func (g *gameAdapter) SetCurrentPlayerIndex(index int) { g.currentPlayerIndex = index }

// playerAdapter implements schmubble.Player backed by a DB row.
type playerAdapter struct {
	id        int64
	isBot     bool
	rack      tiles.Rack
	ready     bool
	active    bool
	turnOrder int
	score     int
}

func (p *playerAdapter) GetID() int64            { return p.id }
func (p *playerAdapter) IsBot() bool             { return p.isBot }
func (p *playerAdapter) GetRack() tiles.Rack     { return p.rack }
func (p *playerAdapter) SetRack(rack tiles.Rack) { p.rack = rack }
func (p *playerAdapter) Pending() bool           { return !p.ready }
func (p *playerAdapter) Ready() bool             { return p.ready }
func (p *playerAdapter) IsActive() bool          { return p.active }
func (p *playerAdapter) Forfeit()                { p.active = false }
func (p *playerAdapter) GetTurnOrder() int       { return p.turnOrder }
func (p *playerAdapter) SetTurnOrder(order int)  { p.turnOrder = order }
func (p *playerAdapter) GetScore() int           { return p.score }
func (p *playerAdapter) AddScore(points int)     { p.score += points }

// moveAdapter implements schmubble.Move backed by a DB row.
type moveAdapter struct {
	moveType   schmubble.MoveType
	payload    string
	turnNumber int
}

func (m *moveAdapter) GetType() schmubble.MoveType { return m.moveType }
func (m *moveAdapter) GetPayload() string          { return m.payload }
func (m *moveAdapter) GetTurnNumber() int          { return m.turnNumber }
func (m *moveAdapter) SetTurnNumber(n int)         { m.turnNumber = n }

// Compile-time checks that the adapters satisfy the pkg interfaces.
var (
	_ schmubble.Game   = (*gameAdapter)(nil)
	_ schmubble.Player = (*playerAdapter)(nil)
	_ schmubble.Move   = (*moveAdapter)(nil)
)
