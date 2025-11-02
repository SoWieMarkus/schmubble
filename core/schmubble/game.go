package schmubble

import (
	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/tiles"
)

type GameState string

const (
	GameStateWaitingForPlayers GameState = "waiting_for_players"
	GameStateInProgress        GameState = "in_progress"
	GameStateAbandoned         GameState = "abandoned"
	GameStateCompleted         GameState = "completed"
)

type Game interface {
	GetID() int64
	GetBag() tiles.Bag
	SetBag(bag tiles.Bag)
	GetBoard() *board.Board
	GetState() GameState
	SetState(state GameState)
	GetCurrentPlayerIndex() int
	SetCurrentPlayerIndex(index int)
}

type game struct {
	bag                tiles.Bag
	board              board.Board
	state              GameState
	currentPlayerIndex int
	id                 int64
}

func (m *game) GetID() int64 {
	return m.id
}

func (m *game) GetBag() tiles.Bag {
	return m.bag
}

func (m *game) SetBag(bag tiles.Bag) {
	m.bag = bag
}

func (m *game) GetBoard() *board.Board {
	return &m.board
}

func (m *game) GetState() GameState {
	return m.state
}

func (m *game) SetState(state GameState) {
	m.state = state
}

func (m *game) GetCurrentPlayerIndex() int {
	return m.currentPlayerIndex
}

func (m *game) SetCurrentPlayerIndex(index int) {
	m.currentPlayerIndex = index
}
