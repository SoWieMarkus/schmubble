package game

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/testlib"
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
	tests := []struct {
		name          string
		game          Game
		players       []Player
		expectedError error
		expectedState GameState
	}{
		{
			name: "wrong game state abandoned",
			game: &mockGame{
				state: GameStateAbandoned,
			},
			players:       []Player{},
			expectedError: errInvalidState,
			expectedState: GameStateAbandoned,
		},
		{
			name: "wrong game state completed",
			game: &mockGame{
				state: GameStateCompleted,
			},
			players:       []Player{},
			expectedError: errInvalidState,
			expectedState: GameStateCompleted,
		},
		{
			name: "wrong game state in progress",
			game: &mockGame{
				state: GameStateInProgress,
			},
			players:       []Player{},
			expectedError: errInvalidState,
			expectedState: GameStateInProgress,
		},
		{
			name: "not all players ready",
			game: &mockGame{
				state: GameStateWaitingForPlayers,
			},
			players: []Player{
				&mockPlayer{ID: 1, ready: true},
				&mockPlayer{ID: 2, ready: false},
			},
			expectedError: errNotAllPlayersReady,
			expectedState: GameStateWaitingForPlayers,
		},
		{
			name: "insufficient players, game abandoned",
			game: &mockGame{
				state: GameStateWaitingForPlayers,
			},
			players: []Player{
				&mockPlayer{ID: 1, ready: true},
			},
			expectedError: nil,
			expectedState: GameStateAbandoned,
		},
		{
			name: "successful start",
			game: &mockGame{
				state: GameStateWaitingForPlayers,
			},
			players: []Player{
				&mockPlayer{ID: 1, ready: true},
				&mockPlayer{ID: 2, ready: true},
			},
			expectedError: nil,
			expectedState: GameStateInProgress,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schmubble := NewSchmubbleGame(tt.game, tt.players, nil)
			err := schmubble.Start()

			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}

			if schmubble.game.GetState() != tt.expectedState {
				t.Errorf("Expected game state: %v, got: %v", tt.expectedState, schmubble.game.GetState())
			}
		})
	}
}
