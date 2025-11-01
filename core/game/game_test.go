package game

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/testlib"
)

type mockMove struct {
	Type       MoveType
	Payload    string
	turnNumber int
}

func (m mockMove) GetType() MoveType {
	return m.Type
}

func (m mockMove) GetPayload() string {
	return m.Payload
}

func (m *mockMove) SetTurnNumber(turnNumber int) {
	m.turnNumber = turnNumber
}

func (m mockMove) GetTurnNumber() int {
	return m.turnNumber
}

type mockPlayer struct {
	ID        int64
	rack      Rack
	ready     bool
	forfeited bool
	turnOrder int
	score     int
	isBot     bool
}

func (m *mockPlayer) GetID() int64 {
	return m.ID
}

func (m *mockPlayer) IsBot() bool {
	return m.isBot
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

func (m *mockPlayer) HasForfeited() bool {
	return m.forfeited
}

func (m *mockPlayer) SetTurnOrder(order int) {
	m.turnOrder = order
}

func (m *mockPlayer) GetTurnOrder() int {
	return m.turnOrder
}

func (m *mockPlayer) SetForfeited() {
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
	id                 int64
}

func (m *mockGame) GetID() int64 {
	return m.id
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
		name            string
		game            Game
		players         []Player
		expectedPlayers []Player
		expectedBag     Bag
		expectedError   error
		expectedState   GameState
	}{
		{
			name: "wrong game state abandoned",
			game: &mockGame{
				state: GameStateAbandoned,
			},
			players:         []Player{},
			expectedPlayers: []Player{},
			expectedError:   errInvalidState,
			expectedState:   GameStateAbandoned,
		},
		{
			name: "wrong game state completed",
			game: &mockGame{
				state: GameStateCompleted,
			},
			players:         []Player{},
			expectedPlayers: []Player{},
			expectedError:   errInvalidState,
			expectedState:   GameStateCompleted,
		},
		{
			name: "wrong game state in progress",
			game: &mockGame{
				state: GameStateInProgress,
			},
			players:         []Player{},
			expectedPlayers: []Player{},
			expectedError:   errInvalidState,
			expectedState:   GameStateInProgress,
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
			expectedPlayers: []Player{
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
			expectedPlayers: []Player{
				&mockPlayer{ID: 1, ready: true},
			},
			expectedError: nil,
			expectedState: GameStateAbandoned,
		},
		{
			name: "successful start",
			game: &mockGame{
				state: GameStateWaitingForPlayers,
				bag: NewBag([]board.Tile{
					// Tiles to player 1
					board.NewTile('A', 1),
					board.NewTile('B', 1),
					board.NewTile('C', 1),
					board.NewTile('D', 1),
					board.NewTile('E', 1),
					board.NewTile('F', 1),
					board.NewTile('G', 1),
					// Tiles to player 2
					board.NewTile('H', 1),
					board.NewTile('I', 1),
					board.NewTile('J', 1),
					board.NewTile('K', 1),
					board.NewTile('L', 1),
					board.NewTile('M', 1),
					board.NewTile('N', 1),

					// Remaining tiles in bag
					board.NewTile('O', 1),
				}),
			},
			players: []Player{
				&mockPlayer{ID: 1, ready: true},
				&mockPlayer{ID: 2, ready: true},
			},
			expectedPlayers: []Player{
				&mockPlayer{
					ID:        1,
					ready:     true,
					turnOrder: 0,
					rack: []board.Tile{
						board.NewTile('A', 1),
						board.NewTile('B', 1),
						board.NewTile('C', 1),
						board.NewTile('D', 1),
						board.NewTile('E', 1),
						board.NewTile('F', 1),
						board.NewTile('G', 1),
					},
				},
				&mockPlayer{
					ID:        2,
					ready:     true,
					turnOrder: 1,
					rack: []board.Tile{
						board.NewTile('H', 1),
						board.NewTile('I', 1),
						board.NewTile('J', 1),
						board.NewTile('K', 1),
						board.NewTile('L', 1),
						board.NewTile('M', 1),
						board.NewTile('N', 1),
					},
				},
			},
			expectedError: nil,
			expectedState: GameStateInProgress,
			expectedBag: NewBag([]board.Tile{
				board.NewTile('O', 1),
			}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schmubble := NewSchmubbleGame(tt.game, tt.players, nil, &dictionary.Language{})
			err := schmubble.Start()

			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}

			if schmubble.Game.GetState() != tt.expectedState {
				t.Errorf("Expected game state: %v, got: %v", tt.expectedState, schmubble.Game.GetState())
			}

			for i := range schmubble.Players {
				if !reflect.DeepEqual(schmubble.Players[i], tt.expectedPlayers[i]) {
					t.Errorf("Expected player at index %d: %v, got: %v", i, tt.expectedPlayers[i], schmubble.Players[i])
				}
			}

			if !reflect.DeepEqual(schmubble.Game.GetBag(), tt.expectedBag) {
				t.Errorf("Expected bag: %v, got: %v", tt.expectedBag, schmubble.Game.GetBag())
			}
		})
	}
}

func TestSchmubble_GetCurrentPlayer(t *testing.T) {
	tests := []struct {
		name           string
		currentIndex   int
		players        []Player
		expectedPlayer Player
		expectPanic    bool
	}{
		{
			name:         "single player",
			currentIndex: 0,
			players: []Player{
				&mockPlayer{ID: 1, turnOrder: 0},
			},
			expectedPlayer: &mockPlayer{ID: 1, turnOrder: 0},
			expectPanic:    false,
		},
		{
			name:         "multiple players, first player's turn",
			currentIndex: 0,
			players: []Player{
				&mockPlayer{ID: 1, turnOrder: 0},
				&mockPlayer{ID: 2, turnOrder: 1},
			},
			expectedPlayer: &mockPlayer{ID: 1, turnOrder: 0},
			expectPanic:    false,
		},
		{
			name:         "multiple players, second player's turn",
			currentIndex: 1,
			players: []Player{
				&mockPlayer{ID: 1, turnOrder: 0},
				&mockPlayer{ID: 2, turnOrder: 1},
			},
			expectedPlayer: &mockPlayer{ID: 2, turnOrder: 1},
			expectPanic:    false,
		},
		{
			name:         "current index out of bounds",
			currentIndex: 2,
			players: []Player{
				&mockPlayer{ID: 1, turnOrder: 0},
				&mockPlayer{ID: 2, turnOrder: 1},
			},
			expectedPlayer: nil,
			expectPanic:    true,
		},
		{
			name:         "negative current index",
			currentIndex: -1,
			players: []Player{
				&mockPlayer{ID: 1, turnOrder: 0},
				&mockPlayer{ID: 2, turnOrder: 1},
			},
			expectedPlayer: nil,
			expectPanic:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := &mockGame{
				currentPlayerIndex: tt.currentIndex,
			}
			schmubble := NewSchmubbleGame(game, tt.players, nil, &dictionary.Language{})

			defer func() {
				if r := recover(); (r != nil) != tt.expectPanic {
					t.Errorf("Did not expect panic, but got one: %v", r)
				}
			}()
			player := schmubble.GetCurrentPlayer()
			if !reflect.DeepEqual(player, tt.expectedPlayer) {
				t.Errorf("Expected player: %v, got: %v", tt.expectedPlayer, player)
			}
		})
	}
}

func TestSchmubble_amountOfActivePlayers(t *testing.T) {
	tests := []struct {
		name           string
		players        []Player
		expectedActive int
	}{
		{
			name:           "no players",
			players:        []Player{},
			expectedActive: 0,
		},
		{
			name: "all active players",
			players: []Player{
				&mockPlayer{ID: 1, forfeited: false},
				&mockPlayer{ID: 2, forfeited: false},
			},
			expectedActive: 2,
		},
		{
			name: "some forfeited players",
			players: []Player{
				&mockPlayer{ID: 1, forfeited: false},
				&mockPlayer{ID: 2, forfeited: true},
				&mockPlayer{ID: 3, forfeited: false},
			},
			expectedActive: 2,
		},
		{
			name: "all forfeited players",
			players: []Player{
				&mockPlayer{ID: 1, forfeited: true},
				&mockPlayer{ID: 2, forfeited: true},
			},
			expectedActive: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schmubble := NewSchmubbleGame(&mockGame{}, tt.players, nil, &dictionary.Language{})
			activeCount := schmubble.amountOfActivePlayers()
			if activeCount != tt.expectedActive {
				t.Errorf("Expected active players: %d, got: %d", tt.expectedActive, activeCount)
			}
		})
	}
}

func TestSchmubble_checkFinishByEmptyRack(t *testing.T) {
	tests := []struct {
		name          string
		bag           Bag
		players       []Player
		expectedError error
	}{
		{
			name: "bag not empty",
			bag: NewBag([]board.Tile{
				board.NewTile('A', 1),
			}),
			players: []Player{
				&mockPlayer{ID: 1, rack: NewRack([]board.Tile{board.NewTile('B', 1)})},
			},
			expectedError: errFinishRemainingTilesInBag,
		},
		{
			name: "no player with empty rack",
			bag:  NewBag([]board.Tile{}),
			players: []Player{
				&mockPlayer{ID: 1, rack: NewRack([]board.Tile{board.NewTile('B', 1)})},
				&mockPlayer{ID: 2, rack: NewRack([]board.Tile{board.NewTile('C', 1)})},
			},
			expectedError: errFinishNoPlayerEmptiedRack,
		},
		{
			name: "player with empty rack",
			bag:  NewBag([]board.Tile{}),
			players: []Player{
				&mockPlayer{ID: 1, rack: NewRack([]board.Tile{})},
				&mockPlayer{ID: 2, rack: NewRack([]board.Tile{board.NewTile('C', 1)})},
			},
			expectedError: nil,
		},
		{
			name: "ignore forfeited player with empty rack",
			bag:  NewBag([]board.Tile{}),
			players: []Player{
				&mockPlayer{ID: 1, rack: NewRack([]board.Tile{board.Joker()})},
				&mockPlayer{ID: 2, rack: NewRack([]board.Tile{board.NewTile('C', 1)})},
				&mockPlayer{ID: 3, rack: NewRack([]board.Tile{}), forfeited: true},
			},
			expectedError: errFinishNoPlayerEmptiedRack,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schmubble := NewSchmubbleGame(&mockGame{bag: tt.bag}, tt.players, nil, &dictionary.Language{})
			err := schmubble.checkFinishByEmptyRack()
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}
		})
	}
}

func TestSchmubble_checkFinishByConsecutivePasses(t *testing.T) {
	tests := []struct {
		name          string
		players       []Player
		moves         []Move
		expectedError error
	}{
		{
			name: "not enough moves",
			players: []Player{
				&mockPlayer{ID: 1},
				&mockPlayer{ID: 2},
			},
			moves: []Move{
				&mockMove{Type: MoveTypePass},
				&mockMove{Type: MoveTypeForfeit},
				&mockMove{Type: MoveTypePass},
			},
			expectedError: errFinishNotEnoughConsecutiveMoves,
		},
		{
			name: "enough moves but not all passes or forfeits",
			players: []Player{
				&mockPlayer{ID: 1},
				&mockPlayer{ID: 2},
			},
			moves: []Move{
				&mockMove{Type: MoveTypePass},
				&mockMove{Type: MoveTypePlace},
				&mockMove{Type: MoveTypePass},
				&mockMove{Type: MoveTypeForfeit},
			},
			expectedError: errFinishLastMovesNotAllPassesOrForfeits,
		},
		{
			name: "enough moves all passes",
			players: []Player{
				&mockPlayer{ID: 1},
				&mockPlayer{ID: 2},
			},
			moves: []Move{
				&mockMove{Type: MoveTypePass},
				&mockMove{Type: MoveTypePass},
				&mockMove{Type: MoveTypePass},
				&mockMove{Type: MoveTypePass},
			},
			expectedError: nil,
		},
		{
			name: "enough moves all forfeits",
			players: []Player{
				&mockPlayer{ID: 1},
				&mockPlayer{ID: 2},
			},
			moves: []Move{
				&mockMove{Type: MoveTypeForfeit},
				&mockMove{Type: MoveTypeForfeit},
				&mockMove{Type: MoveTypeForfeit},
				&mockMove{Type: MoveTypeForfeit},
			},
			expectedError: nil,
		},
		{
			name: "enough moves mixed forfeits and passes",
			players: []Player{
				&mockPlayer{ID: 1},
				&mockPlayer{ID: 2},
			},
			moves: []Move{
				&mockMove{Type: MoveTypePass},
				&mockMove{Type: MoveTypeForfeit},
				&mockMove{Type: MoveTypeForfeit},
				&mockMove{Type: MoveTypePass},
			},
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schmubble := NewSchmubbleGame(&mockGame{}, tt.players, tt.moves, &dictionary.Language{})
			err := schmubble.checkFinishByConsecutivePasses()
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}
		})
	}
}

func TestSchmubble_GetID(t *testing.T) {
	gameID := int64(42)
	schmubble := NewSchmubbleGame(&mockGame{id: gameID}, []Player{}, nil, &dictionary.Language{})

	if schmubble.GetID() != gameID {
		t.Errorf("Expected game ID: %d, got: %d", gameID, schmubble.GetID())
	}
}

func TestSchmubble_loadBoard(t *testing.T) {
	tests := []struct {
		name          string
		moves         []Move
		expectedTiles []board.TilePlacement
	}{
		{
			name: "load board with placed tiles",
			moves: []Move{
				&mockMove{
					Type: MoveTypePlace,
					Payload: EncodeTilePlacements([]board.TilePlacement{
						{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
					}),
				},
				&mockMove{
					Type: MoveTypePass,
					// Should be ignored since type is pass
					Payload: EncodeTilePlacements([]board.TilePlacement{
						{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					}),
				},
			},
			expectedTiles: []board.TilePlacement{
				{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
			},
		},
		{
			name: "ignore move types other than place",
			moves: []Move{
				&mockMove{
					Type: MoveTypePlace,
					Payload: EncodeTilePlacements([]board.TilePlacement{
						{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
					}),
				},
				// Should be ignored since type is not place
				&mockMove{
					Type: MoveTypePass,
					Payload: EncodeTilePlacements([]board.TilePlacement{
						{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					}),
				},
				&mockMove{
					Type: MoveTypeForfeit,
					Payload: EncodeTilePlacements([]board.TilePlacement{
						{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					}),
				},
				&mockMove{
					Type: MoveTypeExchange,
					Payload: EncodeTilePlacements([]board.TilePlacement{
						{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					}),
				},
			},
			expectedTiles: []board.TilePlacement{
				{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
			},
		},
		{
			name: "load board with multiple placed tiles",
			moves: []Move{
				&mockMove{
					Type: MoveTypePlace,
					Payload: EncodeTilePlacements([]board.TilePlacement{
						{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
						{Tile: board.NewTile('B', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
						{Tile: board.NewTile('C', 1), Coordinate: board.Coordinate{Row: 0, Column: 2}},
						{Tile: board.NewTile('D', 1), Coordinate: board.Coordinate{Row: 0, Column: 3}},
					}),
				},
				&mockMove{
					Type: MoveTypePass,
					// Should be ignored since type is pass
					Payload: EncodeTilePlacements([]board.TilePlacement{
						{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					}),
				},
			},
			expectedTiles: []board.TilePlacement{
				{Tile: board.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
				{Tile: board.NewTile('B', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
				{Tile: board.NewTile('C', 1), Coordinate: board.Coordinate{Row: 0, Column: 2}},
				{Tile: board.NewTile('D', 1), Coordinate: board.Coordinate{Row: 0, Column: 3}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaultBoard, err := board.Default()
			if err != nil {
				t.Fatalf("Failed to create default board: %v", err)
			}
			game := &mockGame{
				board: *defaultBoard,
			}

			schmubble := NewSchmubbleGame(game, []Player{}, tt.moves, &dictionary.Language{})
			loadedBoard := schmubble.loadBoard()

			for _, expectedPlacement := range tt.expectedTiles {
				cell := loadedBoard.GetCell(expectedPlacement.Coordinate)
				if cell.IsEmpty() {
					t.Errorf("Expected tile %v at coordinate %v, but cell is empty", expectedPlacement.Tile, expectedPlacement.Coordinate)
				}
				tile := cell.Tile
				if *tile != expectedPlacement.Tile {
					t.Errorf("Expected tile %v at coordinate %v, but got %v", expectedPlacement.Tile, expectedPlacement.Coordinate, tile)
				}
			}

			tiles := 0
			for row := 0; row < loadedBoard.Height(); row++ {
				for col := 0; col < loadedBoard.Width(); col++ {
					coord := board.Coordinate{Row: row, Column: col}
					cell := loadedBoard.GetCell(coord)
					if cell == nil {
						continue
					}
					if cell.IsEmpty() {
						continue
					}
					tiles++
				}
			}

			if tiles != len(tt.expectedTiles) {
				t.Errorf("Expected total tiles on board: %d, got: %d", len(tt.expectedTiles), tiles)
			}
		})
	}
}
