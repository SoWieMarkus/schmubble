package game

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
)

type mockPlayer struct {
	ID        int64
	rack      Rack
	ready     bool
	forfeited bool
	turnOrder int
	score     int
}

func (m *mockPlayer) GetID() int64 {
	return m.ID
}

func (m *mockPlayer) GetRack() Rack {
	return m.rack
}

func (m *mockPlayer) SetRack(rack Rack) {
	m.rack = rack
}

func (m *mockPlayer) Ready() bool {
	return m.ready
}

func (m *mockPlayer) Forfeited() bool {
	return m.forfeited
}
func (m *mockPlayer) SetTurnOrder(order int) {
	m.turnOrder = order
}

func (m *mockPlayer) GetTurnOrder() int {
	return m.turnOrder
}

func (m *mockPlayer) Forfeit() {
	m.forfeited = true
}

func (m *mockPlayer) SetReady(ready bool) {
	m.ready = ready
}

func (m *mockPlayer) AddScore(points int) {
	m.score += points
}

func (m *mockPlayer) GetScore() int {
	return m.score
}

type mockGame struct {
	bag                Bag
	board              board.Board
	state              GameState
	currentPlayerIndex int
}

func (m *mockGame) GetBag() Bag {
	return m.bag
}

func (m *mockGame) SetBag(bag Bag) {
	m.bag = bag
}

func (m *mockGame) GetBoard() *board.Board {
	return &m.board
}

func (m *mockGame) GetState() GameState {
	return m.state
}

func (m *mockGame) SetState(state GameState) {
	m.state = state
}

func (m *mockGame) GetCurrentPlayerIndex() int {
	return m.currentPlayerIndex
}

func (m *mockGame) SetCurrentPlayerIndex(index int) {
	m.currentPlayerIndex = index
}

func TestGame_Start(t *testing.T) {
	game := &mockGame{}
	players := []Player{
		&mockPlayer{ID: 1, ready: true},
		&mockPlayer{ID: 2, ready: true},
	}
	schmubble := NewSchmubbleGame(game, players, nil)

	err := schmubble.Start()
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}
