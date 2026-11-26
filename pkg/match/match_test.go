package match

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/engine"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/testlib"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

func TestGame_Start(t *testing.T) {
	tests := []struct {
		name            string
		game            Game
		players         []Player
		expectedPlayers []Player
		expectedBag     tiles.Bag
		expectedError   error
		expectedState   GameState
	}{
		{
			name: "wrong game state abandoned",
			game: &game{
				state: GameStateAbandoned,
			},
			players:         []Player{},
			expectedPlayers: []Player{},
			expectedError:   ErrInvalidState,
			expectedState:   GameStateAbandoned,
		},
		{
			name: "wrong game state completed",
			game: &game{
				state: GameStateCompleted,
			},
			players:         []Player{},
			expectedPlayers: []Player{},
			expectedError:   ErrInvalidState,
			expectedState:   GameStateCompleted,
		},
		{
			name: "wrong game state in progress",
			game: &game{
				state: GameStateInProgress,
			},
			players:         []Player{},
			expectedPlayers: []Player{},
			expectedError:   ErrInvalidState,
			expectedState:   GameStateInProgress,
		},
		{
			name: "not all players ready",
			game: &game{
				state: GameStateWaitingForPlayers,
			},
			players: []Player{
				&player{ID: 1, ready: true},
				&player{ID: 2, ready: false},
			},
			expectedPlayers: []Player{
				&player{ID: 1, ready: true},
				&player{ID: 2, ready: false},
			},
			expectedError: ErrNotAllPlayersReady,
			expectedState: GameStateWaitingForPlayers,
		},
		{
			name: "insufficient players, game abandoned",
			game: &game{
				state: GameStateWaitingForPlayers,
			},
			players: []Player{
				&player{ID: 1, ready: true},
			},
			expectedPlayers: []Player{
				&player{ID: 1, ready: true},
			},
			expectedError: nil,
			expectedState: GameStateAbandoned,
		},
		{
			name: "successful start",
			game: &game{
				state: GameStateWaitingForPlayers,
				bag: tiles.Bag{
					// Tiles to player 1
					tiles.NewTile('A', 1),
					tiles.NewTile('B', 1),
					tiles.NewTile('C', 1),
					tiles.NewTile('D', 1),
					tiles.NewTile('E', 1),
					tiles.NewTile('F', 1),
					tiles.NewTile('G', 1),
					// Tiles to player 2
					tiles.NewTile('H', 1),
					tiles.NewTile('I', 1),
					tiles.NewTile('J', 1),
					tiles.NewTile('K', 1),
					tiles.NewTile('L', 1),
					tiles.NewTile('M', 1),
					tiles.NewTile('N', 1),

					// Remaining tiles in bag
					tiles.NewTile('O', 1),
				},
			},
			players: []Player{
				&player{ID: 1, ready: true, active: true},
				&player{ID: 2, ready: true, active: true},
			},
			expectedPlayers: []Player{
				&player{
					ID:        1,
					ready:     true,
					turnOrder: 0,
					rack: tiles.Rack{
						tiles.NewTile('A', 1),
						tiles.NewTile('B', 1),
						tiles.NewTile('C', 1),
						tiles.NewTile('D', 1),
						tiles.NewTile('E', 1),
						tiles.NewTile('F', 1),
						tiles.NewTile('G', 1),
					},
					active: true,
				},
				&player{
					ID:        2,
					ready:     true,
					turnOrder: 1,
					rack: tiles.Rack{
						tiles.NewTile('H', 1),
						tiles.NewTile('I', 1),
						tiles.NewTile('J', 1),
						tiles.NewTile('K', 1),
						tiles.NewTile('L', 1),
						tiles.NewTile('M', 1),
						tiles.NewTile('N', 1),
					},
					active: true,
				},
			},
			expectedError: nil,
			expectedState: GameStateInProgress,
			expectedBag: tiles.Bag{
				tiles.NewTile('O', 1),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.game, tt.players, nil, &language.Language{})
			err := m.Start(0)

			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}

			if m.Game.GetState() != tt.expectedState {
				t.Errorf("Expected game state: %v, got: %v", tt.expectedState, m.Game.GetState())
			}

			for i := range m.Players {
				if !reflect.DeepEqual(m.Players[i], tt.expectedPlayers[i]) {
					t.Errorf("Expected player at index %d: %v, got: %v", i, tt.expectedPlayers[i], m.Players[i])
				}
			}

			if !reflect.DeepEqual(m.Game.GetBag(), tt.expectedBag) {
				t.Errorf("Expected bag: %v, got: %v", tt.expectedBag, m.Game.GetBag())
			}
		})
	}
}

func TestSchmubble_Start_FirstPlayer(t *testing.T) {
	starters := map[int64]bool{}
	for first := range uint64(6) {
		players := []Player{
			&player{ID: 1, ready: true, active: true},
			&player{ID: 2, ready: true, active: true},
			&player{ID: 3, ready: true, active: false},
			&player{ID: 4, ready: true, active: true},
		}
		g := &game{state: GameStateWaitingForPlayers, bag: make(tiles.Bag, 30)}
		m := New(g, players, nil, &language.Language{})
		if err := m.Start(first); err != nil {
			t.Fatalf("Start(%d): %v", first, err)
		}
		cur := m.GetCurrentPlayer()
		if cur == nil || !cur.IsActive() {
			t.Fatalf("Start(%d): first player %v is not an active player", first, cur)
		}
		starters[cur.GetID()] = true
	}
	if len(starters) != 3 {
		t.Errorf("expected every active player to be able to start, got %v", starters)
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
				&player{ID: 1, turnOrder: 0},
			},
			expectedPlayer: &player{ID: 1, turnOrder: 0},
			expectPanic:    false,
		},
		{
			name:         "multiple players, first player's turn",
			currentIndex: 0,
			players: []Player{
				&player{ID: 1, turnOrder: 0},
				&player{ID: 2, turnOrder: 1},
			},
			expectedPlayer: &player{ID: 1, turnOrder: 0},
			expectPanic:    false,
		},
		{
			name:         "multiple players, second player's turn",
			currentIndex: 1,
			players: []Player{
				&player{ID: 1, turnOrder: 0},
				&player{ID: 2, turnOrder: 1},
			},
			expectedPlayer: &player{ID: 2, turnOrder: 1},
			expectPanic:    false,
		},
		{
			name:         "current index out of bounds",
			currentIndex: 2,
			players: []Player{
				&player{ID: 1, turnOrder: 0},
				&player{ID: 2, turnOrder: 1},
			},
			expectedPlayer: nil,
			expectPanic:    true,
		},
		{
			name:         "negative current index",
			currentIndex: -1,
			players: []Player{
				&player{ID: 1, turnOrder: 0},
				&player{ID: 2, turnOrder: 1},
			},
			expectedPlayer: nil,
			expectPanic:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := &game{
				currentPlayerIndex: tt.currentIndex,
			}
			m := New(game, tt.players, nil, &language.Language{})

			defer func() {
				if r := recover(); (r != nil) != tt.expectPanic {
					t.Errorf("Did not expect panic, but got one: %v", r)
				}
			}()
			player := m.GetCurrentPlayer()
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
				&player{ID: 1, active: true},
				&player{ID: 2, active: true},
			},
			expectedActive: 2,
		},
		{
			name: "some inactive players",
			players: []Player{
				&player{ID: 1, active: true},
				&player{ID: 2, active: false},
				&player{ID: 3, active: true},
			},
			expectedActive: 2,
		},
		{
			name: "all forfeited players",
			players: []Player{
				&player{ID: 1, active: false},
				&player{ID: 2, active: false},
			},
			expectedActive: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(&game{}, tt.players, nil, &language.Language{})
			activeCount := m.amountOfActivePlayers()
			if activeCount != tt.expectedActive {
				t.Errorf("Expected active players: %d, got: %d", tt.expectedActive, activeCount)
			}
		})
	}
}

func TestSchmubble_checkFinishByEmptyRack(t *testing.T) {
	tests := []struct {
		name          string
		bag           tiles.Bag
		players       []Player
		expectedError error
	}{
		{
			name: "bag not empty",
			bag: tiles.Bag{
				tiles.NewTile('A', 1),
			},
			players: []Player{
				&player{ID: 1, rack: tiles.Rack{tiles.NewTile('B', 1)}},
			},
			expectedError: ErrFinishRemainingTilesInBag,
		},
		{
			name: "no player with empty rack",
			bag:  tiles.Bag{},
			players: []Player{
				&player{ID: 1, active: true, rack: tiles.Rack{tiles.NewTile('B', 1)}},
				&player{ID: 2, active: true, rack: tiles.Rack{tiles.NewTile('C', 1)}},
			},
			expectedError: ErrFinishNoPlayerEmptiedRack,
		},
		{
			name: "player with empty rack",
			bag:  tiles.Bag{},
			players: []Player{
				&player{ID: 1, active: true, rack: tiles.Rack{}},
				&player{ID: 2, active: true, rack: tiles.Rack{tiles.NewTile('C', 1)}},
			},
			expectedError: nil,
		},
		{
			name: "ignore forfeited player with empty rack",
			bag:  tiles.Bag{},
			players: []Player{
				&player{ID: 1, active: true, rack: tiles.Rack{tiles.Joker()}},
				&player{ID: 2, active: true, rack: tiles.Rack{tiles.NewTile('C', 1)}},
				&player{ID: 3, active: false, rack: tiles.Rack{}},
			},
			expectedError: ErrFinishNoPlayerEmptiedRack,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(&game{bag: tt.bag}, tt.players, nil, &language.Language{})
			err := m.checkFinishByEmptyRack()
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
				&player{ID: 1, active: true},
				&player{ID: 2, active: true},
			},
			moves: []Move{
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypePass},
			},
			expectedError: ErrFinishNotEnoughConsecutiveMoves,
		},
		{
			name: "enough moves but not all passes or forfeits",
			players: []Player{
				&player{ID: 1, active: true},
				&player{ID: 2, active: true},
			},
			moves: []Move{
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypePlace},
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypeForfeit},
			},
			expectedError: ErrFinishLastMovesNotAllPassesOrForfeits,
		},
		{
			name: "enough moves all passes",
			players: []Player{
				&player{ID: 1, active: true},
				&player{ID: 2, active: true},
			},
			moves: []Move{
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypePass},
			},
			expectedError: nil,
		},
		{
			name: "enough moves all forfeits",
			players: []Player{
				&player{ID: 1, active: true},
				&player{ID: 2, active: true},
			},
			moves: []Move{
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypeForfeit},
			},
			expectedError: nil,
		},
		{
			name: "enough moves mixed forfeits and passes",
			players: []Player{
				&player{ID: 1, active: true},
				&player{ID: 2, active: true},
			},
			moves: []Move{
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypePass},
			},
			expectedError: nil,
		},
		{
			name: "ignore inactive players when checking for consecutive passes",
			players: []Player{
				&player{ID: 1, active: true},
				&player{ID: 2, active: true},
				&player{ID: 2, active: false},
			},
			moves: []Move{
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypePass},
			},
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(&game{}, tt.players, tt.moves, &language.Language{})
			err := m.checkFinishByConsecutivePasses()
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}
		})
	}
}

func TestSchmubble_GetID(t *testing.T) {
	gameID := int64(42)
	m := New(&game{id: gameID}, []Player{}, nil, &language.Language{})

	if m.GetID() != gameID {
		t.Errorf("Expected game ID: %d, got: %d", gameID, m.GetID())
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
				&move{
					moveType: MoveTypePlace,
					payload: board.EncodeTilePlacements([]board.TilePlacement{
						{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
					}),
				},
				&move{
					moveType: MoveTypePass,
					// Should be ignored since type is pass
					payload: board.EncodeTilePlacements([]board.TilePlacement{
						{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					}),
				},
			},
			expectedTiles: []board.TilePlacement{
				{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
			},
		},
		{
			name: "ignore move types other than place",
			moves: []Move{
				&move{
					moveType: MoveTypePlace,
					payload: board.EncodeTilePlacements([]board.TilePlacement{
						{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
					}),
				},
				// Should be ignored since type is not place
				&move{
					moveType: MoveTypePass,
					payload: board.EncodeTilePlacements([]board.TilePlacement{
						{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					}),
				},
				&move{
					moveType: MoveTypeForfeit,
					payload: board.EncodeTilePlacements([]board.TilePlacement{
						{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					}),
				},
				&move{
					moveType: MoveTypeExchange,
					payload: board.EncodeTilePlacements([]board.TilePlacement{
						{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					}),
				},
			},
			expectedTiles: []board.TilePlacement{
				{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
			},
		},
		{
			name: "load board with multiple placed tiles",
			moves: []Move{
				&move{
					moveType: MoveTypePlace,
					payload: board.EncodeTilePlacements([]board.TilePlacement{
						{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
						{Tile: tiles.NewTile('B', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
						{Tile: tiles.NewTile('C', 1), Coordinate: board.Coordinate{Row: 0, Column: 2}},
						{Tile: tiles.NewTile('D', 1), Coordinate: board.Coordinate{Row: 0, Column: 3}},
					}),
				},
				&move{
					moveType: MoveTypePass,
					// Should be ignored since type is pass
					payload: board.EncodeTilePlacements([]board.TilePlacement{
						{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					}),
				},
			},
			expectedTiles: []board.TilePlacement{
				{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
				{Tile: tiles.NewTile('B', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
				{Tile: tiles.NewTile('C', 1), Coordinate: board.Coordinate{Row: 0, Column: 2}},
				{Tile: tiles.NewTile('D', 1), Coordinate: board.Coordinate{Row: 0, Column: 3}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaultBoard, err := board.Default()
			if err != nil {
				t.Fatalf("Failed to create default board: %v", err)
			}
			game := &game{
				board: *defaultBoard,
			}

			m := New(game, []Player{}, tt.moves, &language.Language{})
			loadedBoard := m.loadBoard()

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

func TestSchmubble_GetResult(t *testing.T) {
	tests := []struct {
		name           string
		players        []Player
		game           Game
		expectedResult *Result
	}{
		{
			name: "game state in progress",
			game: &game{
				state: GameStateInProgress,
			},
			expectedResult: nil,
		},
		{
			name: "game state waiting for players",
			game: &game{
				state: GameStateWaitingForPlayers,
			},
			expectedResult: nil,
		},
		{
			name: "game state abandoned",
			game: &game{
				state: GameStateAbandoned,
			},
			expectedResult: nil,
		},
		{
			name: "single winner",
			players: []Player{
				&player{ID: 1, score: 100, active: true},
				&player{ID: 2, score: 80, active: true},
			},
			game: &game{
				state: GameStateCompleted,
			},
			expectedResult: &Result{
				Winner: []Player{&player{ID: 1, score: 100, active: true}},
				Score:  100,
			},
		},
		{
			name: "draw between players",
			players: []Player{
				&player{ID: 1, score: 90, active: true},
				&player{ID: 2, score: 90, active: true},
				&player{ID: 3, score: 80, active: true},
			},
			game: &game{
				state: GameStateCompleted,
			},
			expectedResult: &Result{
				Winner: []Player{
					&player{ID: 1, score: 90, active: true},
					&player{ID: 2, score: 90, active: true},
				},
				Score: 90,
			},
		},
		{
			name: "forfeited players are ignored",
			players: []Player{
				&player{ID: 1, score: 100, active: false},
				&player{ID: 2, score: 60, active: true},
				&player{ID: 3, score: 80, active: true},
			},
			game: &game{
				state: GameStateCompleted,
			},
			expectedResult: &Result{
				Winner: []Player{&player{ID: 3, score: 80, active: true}},
				Score:  80,
			},
		},
		{
			name: "only one player",
			players: []Player{
				&player{ID: 3, score: 80, active: true},
			},
			game: &game{
				state: GameStateCompleted,
			},
			expectedResult: &Result{
				Winner: []Player{&player{ID: 3, score: 80, active: true}},
				Score:  80,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.game, tt.players, nil, &language.Language{})
			result := m.GetResult()
			if !reflect.DeepEqual(result, tt.expectedResult) {
				t.Errorf("Expected result: %v, got: %v", tt.expectedResult, result)
			}
		})
	}
}

func TestSchmubble_Finish(t *testing.T) {
	tests := []struct {
		name           string
		players        []Player
		game           Game
		moves          []Move
		expectedState  GameState
		expectError    error
		expectedScores map[int64]int
	}{
		{
			name: "game state completed",
			game: &game{
				state: GameStateCompleted,
			},
			players:       []Player{},
			expectedState: GameStateCompleted,
			expectError:   ErrInvalidState,
		},
		{
			name: "game state abandoned",
			game: &game{
				state: GameStateAbandoned,
			},
			players:       []Player{},
			expectedState: GameStateAbandoned,
			expectError:   ErrInvalidState,
		},
		{
			name: "game state waiting for players",
			game: &game{
				state: GameStateWaitingForPlayers,
			},
			players:       []Player{},
			expectedState: GameStateWaitingForPlayers,
			expectError:   ErrInvalidState,
		},
		{
			name: "only one active player remains",
			game: &game{
				state: GameStateInProgress,
			},
			players: []Player{
				&player{ID: 1, active: true, score: 5, rack: tiles.Rack{tiles.NewTile('C', 3)}},
				&player{ID: 2, active: false},
				&player{ID: 3, active: false},
			},
			expectedState:  GameStateCompleted,
			expectError:    nil,
			expectedScores: map[int64]int{1: 5},
		},
		{
			name: "bag empty and at least one player with empty rack",
			game: &game{
				state: GameStateInProgress,
				bag:   tiles.Bag{},
			},
			players: []Player{
				&player{ID: 1, active: true, score: 10, rack: tiles.Rack{}},
				&player{ID: 2, active: true, score: 20, rack: tiles.Rack{tiles.NewTile('C', 3), tiles.Joker()}},
				&player{ID: 3, active: true, score: 30, rack: tiles.Rack{tiles.NewTile('Q', 10)}},
				&player{ID: 4, active: false, score: 40, rack: tiles.Rack{tiles.NewTile('X', 8)}},
			},
			expectedState:  GameStateCompleted,
			expectError:    nil,
			expectedScores: map[int64]int{1: 23, 2: 17, 3: 20, 4: 40},
		},
		{
			name: "last n times 2 moves are all passes or forfeits",
			game: &game{
				state: GameStateInProgress,
				bag:   tiles.Bag{tiles.NewTile('B', 1)},
			},
			players: []Player{
				&player{ID: 1, active: true, score: 10, rack: tiles.Rack{tiles.NewTile('C', 1)}},
				&player{ID: 2, active: true, score: 10, rack: tiles.Rack{tiles.NewTile('C', 1), tiles.NewTile('D', 2)}},
			},
			moves: []Move{
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypePass},
			},
			expectedState:  GameStateCompleted,
			expectError:    nil,
			expectedScores: map[int64]int{1: 9, 2: 7},
		},
		{
			name: "last n times 2 are not all passes or forfeits",
			game: &game{
				state: GameStateInProgress,
				bag:   tiles.Bag{tiles.NewTile('B', 1)},
			},
			players: []Player{
				&player{ID: 1, active: true, rack: tiles.Rack{tiles.NewTile('C', 1)}},
				&player{ID: 2, active: true, rack: tiles.Rack{tiles.NewTile('C', 1)}},
			},
			moves: []Move{
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypePlace},
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypePass},
			},
			expectedState: GameStateInProgress,
			expectError:   ErrGameCanNotBeFinished,
		},
		{
			name: "two active player remains and bag not empty",
			game: &game{
				state: GameStateInProgress,
				bag: tiles.Bag{
					tiles.NewTile('A', 1),
				},
			},
			players: []Player{
				&player{ID: 1, active: true, rack: tiles.Rack{tiles.NewTile('B', 1)}},
				&player{ID: 2, active: true, rack: tiles.Rack{tiles.NewTile('C', 1)}},
			},
			expectedState: GameStateInProgress,
			expectError:   ErrGameCanNotBeFinished,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.game, tt.players, tt.moves, &language.Language{})

			if err := m.Finish(); !testlib.CompareErrors(err, tt.expectError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectError, err)
			}
			if m.Game.GetState() != tt.expectedState {
				t.Errorf("Expected game state: %v, got: %v", tt.expectedState, m.Game.GetState())
			}
			for _, p := range m.Players {
				expected, ok := tt.expectedScores[p.GetID()]
				if ok && p.GetScore() != expected {
					t.Errorf("Expected score %d for player %d, got %d", expected, p.GetID(), p.GetScore())
				}
			}
		})
	}
}

func TestSchmubble_applyPlaceMove(t *testing.T) {
	dictionary, err := language.NewDAWG("AB")
	if err != nil {
		t.Fatalf("Failed to build dictionary: %v", err)
	}

	language := &language.Language{
		Alphabet:   []rune("AB"),
		Dictionary: dictionary,
	}

	tests := []struct {
		name          string
		player        Player
		move          Move
		expectedRack  tiles.Rack
		initialBag    tiles.Bag
		expectedBag   tiles.Bag
		expectedError error
	}{
		{
			name: "invalid payload",
			initialBag: tiles.Bag{
				tiles.NewTile('A', 1),
			},
			player: &player{
				active: true,
				rack:   tiles.Rack{},
			},
			expectedRack: tiles.Rack{},
			expectedBag: tiles.Bag{
				tiles.NewTile('A', 1),
			},
			move: &move{
				moveType: MoveTypePlace,
				payload:  "INVALID",
			},
			expectedError: ErrInvalidPayload,
		},
		{
			name: "no tiles to place",
			initialBag: tiles.Bag{
				tiles.NewTile('A', 1),
			},
			player: &player{
				active: true,
				rack:   tiles.Rack{},
			},
			expectedRack: tiles.Rack{},
			expectedBag: tiles.Bag{
				tiles.NewTile('A', 1),
			},
			move: &move{
				moveType: MoveTypePlace,
				payload:  board.EncodeTilePlacements([]board.TilePlacement{}),
			},
			expectedError: ErrNoTilesToPlace,
		},
		{
			name: "too many tiles to place",
			initialBag: tiles.Bag{
				tiles.NewTile('A', 1),
			},
			player: &player{
				active: true,
				// In theory this rack is in a state that should not be possible in a real game,
				// but we want to test the error handling here.
				rack: tiles.Rack{
					tiles.NewTile('A', 1),
					tiles.NewTile('B', 1),
					tiles.NewTile('C', 1),
					tiles.NewTile('D', 1),
					tiles.NewTile('E', 1),
					tiles.NewTile('F', 1),
					tiles.NewTile('G', 1),
					tiles.NewTile('H', 1),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('A', 1),
				tiles.NewTile('B', 1),
				tiles.NewTile('C', 1),
				tiles.NewTile('D', 1),
				tiles.NewTile('E', 1),
				tiles.NewTile('F', 1),
				tiles.NewTile('G', 1),
				tiles.NewTile('H', 1),
			},
			expectedBag: tiles.Bag{
				tiles.NewTile('A', 1),
			},
			move: &move{
				moveType: MoveTypePlace,
				payload: board.EncodeTilePlacements([]board.TilePlacement{
					{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
					{Tile: tiles.NewTile('B', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
					{Tile: tiles.NewTile('C', 1), Coordinate: board.Coordinate{Row: 0, Column: 2}},
					{Tile: tiles.NewTile('D', 1), Coordinate: board.Coordinate{Row: 0, Column: 3}},
					{Tile: tiles.NewTile('E', 1), Coordinate: board.Coordinate{Row: 0, Column: 4}},
					{Tile: tiles.NewTile('F', 1), Coordinate: board.Coordinate{Row: 0, Column: 5}},
					{Tile: tiles.NewTile('G', 1), Coordinate: board.Coordinate{Row: 0, Column: 6}},
					{Tile: tiles.NewTile('H', 1), Coordinate: board.Coordinate{Row: 0, Column: 7}},
				}),
			},
			expectedError: ErrTooManyTilesToPlace,
		},
		{
			name:       "tile not in rack",
			initialBag: tiles.Bag{},
			player: &player{
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('A', 1),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('A', 1),
			},
			expectedBag: tiles.Bag{},
			move: &move{
				moveType: MoveTypePlace,
				payload: board.EncodeTilePlacements([]board.TilePlacement{
					{Tile: tiles.NewTile('X', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
				}),
			},
			expectedError: ErrTileNotInRack,
		},
		{
			name:       "invalid placement",
			initialBag: tiles.Bag{},
			player: &player{
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('A', 1),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('A', 1),
			},
			expectedBag: tiles.Bag{},
			move: &move{
				moveType: MoveTypePlace,
				payload: board.EncodeTilePlacements([]board.TilePlacement{
					{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: -1, Column: -1}},
				}),
			},
			expectedError: engine.ErrValidatorInvalidCell(-1, -1),
		},
		{
			name:       "tiles not aligned",
			initialBag: tiles.Bag{},
			player: &player{
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('A', 1),
					tiles.NewTile('B', 1),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('A', 1),
				tiles.NewTile('B', 1),
			},
			expectedBag: tiles.Bag{},
			move: &move{
				moveType: MoveTypePlace,
				payload: board.EncodeTilePlacements([]board.TilePlacement{
					{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 1, Column: 1}},
					{Tile: tiles.NewTile('B', 1), Coordinate: board.Coordinate{Row: 2, Column: 2}},
				}),
			},
			expectedError: engine.ErrValidatorPlacementsNotAligned,
		},
		{
			name: "valid placement",
			initialBag: tiles.Bag{
				tiles.NewTile('C', 1),
				tiles.NewTile('D', 1),
			},
			player: &player{
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('A', 1),
					tiles.NewTile('B', 1),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('C', 1),
				tiles.NewTile('D', 1),
			},
			expectedBag: tiles.Bag{},
			move: &move{
				moveType: MoveTypePlace,
				payload: board.EncodeTilePlacements([]board.TilePlacement{
					{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 7, Column: 7}},
					{Tile: tiles.NewTile('B', 1), Coordinate: board.Coordinate{Row: 7, Column: 8}},
				}),
			},
			expectedError: nil,
		},
		{
			name: "valid placement with joker",
			initialBag: tiles.Bag{
				tiles.NewTile('C', 1),
				tiles.NewTile('D', 1),
			},
			player: &player{
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('A', 1),
					tiles.Joker(),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('C', 1),
				tiles.NewTile('D', 1),
			},
			expectedBag: tiles.Bag{},
			move: &move{
				moveType: MoveTypePlace,
				payload: board.EncodeTilePlacements([]board.TilePlacement{
					{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 7, Column: 7}},
					{Tile: tiles.Tile{Letter: 'B', Score: 0, IsJoker: true}, Coordinate: board.Coordinate{Row: 7, Column: 8}},
				}),
			},
			expectedError: nil,
		},
		{
			name:       "joker placed without joker in rack",
			initialBag: tiles.Bag{},
			player: &player{
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('A', 1),
					tiles.NewTile('B', 1),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('A', 1),
				tiles.NewTile('B', 1),
			},
			expectedBag: tiles.Bag{},
			move: &move{
				moveType: MoveTypePlace,
				payload: board.EncodeTilePlacements([]board.TilePlacement{
					{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 7, Column: 7}},
					{Tile: tiles.Tile{Letter: 'B', Score: 0, IsJoker: true}, Coordinate: board.Coordinate{Row: 7, Column: 8}},
				}),
			},
			expectedError: ErrTileNotInRack,
		},
		{
			name:       "joker with letter outside of alphabet",
			initialBag: tiles.Bag{},
			player: &player{
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('A', 1),
					tiles.Joker(),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('A', 1),
				tiles.Joker(),
			},
			expectedBag: tiles.Bag{},
			move: &move{
				moveType: MoveTypePlace,
				payload: board.EncodeTilePlacements([]board.TilePlacement{
					{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 7, Column: 7}},
					{Tile: tiles.Tile{Letter: 'Z', Score: 0, IsJoker: true}, Coordinate: board.Coordinate{Row: 7, Column: 8}},
				}),
			},
			expectedError: ErrInvalidJokerTile,
		},
		{
			name:       "joker with score",
			initialBag: tiles.Bag{},
			player: &player{
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('A', 1),
					tiles.Joker(),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('A', 1),
				tiles.Joker(),
			},
			expectedBag: tiles.Bag{},
			move: &move{
				moveType: MoveTypePlace,
				payload: board.EncodeTilePlacements([]board.TilePlacement{
					{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 7, Column: 7}},
					{Tile: tiles.Tile{Letter: 'B', Score: 3, IsJoker: true}, Coordinate: board.Coordinate{Row: 7, Column: 8}},
				}),
			},
			expectedError: ErrInvalidJokerTile,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			boardOfGame, err := board.Default()
			if err != nil {
				t.Fatalf("Failed to create default board: %v", err)
			}
			game := &game{
				bag:   tt.initialBag,
				board: *boardOfGame,
			}
			m := New(game, []Player{tt.player}, nil, language)

			err = m.applyPlaceMove(tt.player, tt.move)
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}

			if !reflect.DeepEqual(tt.player.GetRack(), tt.expectedRack) {
				t.Errorf("Expected rack: %v, got: %v", tt.expectedRack, tt.player.GetRack())
			}
			if !reflect.DeepEqual(m.Game.GetBag(), tt.expectedBag) {
				t.Errorf("Expected bag: %v, got: %v", tt.expectedBag, m.Game.GetBag())
			}
		})
	}
}

func TestSchmubble_applyExchangeMove(t *testing.T) {
	tests := []struct {
		name          string
		initialBag    tiles.Bag
		player        Player
		move          Move
		expectedRack  tiles.Rack
		expectedBag   tiles.Bag
		expectedError error
	}{
		{
			name: "successful exchange",
			initialBag: tiles.Bag{
				tiles.NewTile('A', 1),
				tiles.NewTile('B', 1),
				tiles.NewTile('C', 1),
			},
			player: &player{
				ID:     1,
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('D', 1),
					tiles.NewTile('E', 1),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('A', 1),
				tiles.NewTile('B', 1),
			},
			expectedBag: tiles.Bag{
				tiles.NewTile('C', 1),
				tiles.NewTile('D', 1),
				tiles.NewTile('E', 1),
			},
			move: &move{
				moveType: MoveTypeExchange,
				payload:  tiles.EncodeTiles([]tiles.Tile{tiles.NewTile('D', 1), tiles.NewTile('E', 1)}),
			},
		},
		{
			name: "invalid payload",
			initialBag: tiles.Bag{
				tiles.NewTile('A', 1),
				tiles.NewTile('B', 1),
				tiles.NewTile('C', 1),
			},
			player: &player{
				ID:     1,
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('D', 1),
					tiles.NewTile('E', 1),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('D', 1),
				tiles.NewTile('E', 1),
			},
			expectedBag: tiles.Bag{
				tiles.NewTile('A', 1),
				tiles.NewTile('B', 1),
				tiles.NewTile('C', 1),
			},
			move: &move{
				moveType: MoveTypeExchange,
				payload:  "INVALID",
			},
			expectedError: ErrInvalidPayload,
		},
		{
			name: "tile not in rack",
			initialBag: tiles.Bag{
				tiles.NewTile('A', 1),
				tiles.NewTile('B', 1),
				tiles.NewTile('C', 1),
			},
			player: &player{
				ID:     1,
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('D', 1),
					tiles.NewTile('E', 1),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('D', 1),
				tiles.NewTile('E', 1),
			},
			expectedBag: tiles.Bag{
				tiles.NewTile('A', 1),
				tiles.NewTile('B', 1),
				tiles.NewTile('C', 1),
			},
			move: &move{
				moveType: MoveTypeExchange,
				payload:  tiles.EncodeTiles([]tiles.Tile{tiles.NewTile('X', 1)}),
			},
			expectedError: ErrTileNotInRack,
		},
		{
			name:       "tile not in bag",
			initialBag: tiles.Bag{},
			player: &player{
				ID:     1,
				active: true,
				rack: tiles.Rack{
					tiles.NewTile('D', 1),
					tiles.NewTile('E', 1),
				},
			},
			expectedRack: tiles.Rack{
				tiles.NewTile('D', 1),
				tiles.NewTile('E', 1),
			},
			expectedBag: tiles.Bag{},
			move: &move{
				moveType: MoveTypeExchange,
				payload:  tiles.EncodeTiles([]tiles.Tile{tiles.NewTile('D', 1)}),
			},
			expectedError: ErrNoTilesToExchangeAvailable,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			game := &game{
				bag: tt.initialBag,
			}
			m := New(game, []Player{tt.player}, nil, &language.Language{})

			err := m.applyExchangeMove(tt.player, tt.move)
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}

			if !reflect.DeepEqual(tt.player.GetRack(), tt.expectedRack) {
				t.Errorf("Expected rack: %v, got: %v", tt.expectedRack, tt.player.GetRack())
			}
			if !reflect.DeepEqual(m.Game.GetBag(), tt.expectedBag) {
				t.Errorf("Expected bag: %v, got: %v", tt.expectedBag, m.Game.GetBag())
			}
		})
	}
}

func TestSchmubble_Validate(t *testing.T) {
	dictionary, err := language.NewDAWG("AB")
	if err != nil {
		t.Fatalf("Failed to build dictionary: %v", err)
	}

	language := &language.Language{
		Dictionary: dictionary,
	}

	tests := []struct {
		name          string
		tiles         []board.TilePlacement
		result        *board.Result
		expectedError error
	}{
		{
			name:          "no tiles placed",
			tiles:         []board.TilePlacement{},
			result:        nil,
			expectedError: ErrNoTilesToPlace,
		},
		{
			name: "too many tiles to be placed",
			tiles: []board.TilePlacement{
				{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 0, Column: 0}},
				{Tile: tiles.NewTile('B', 1), Coordinate: board.Coordinate{Row: 0, Column: 1}},
				{Tile: tiles.NewTile('C', 1), Coordinate: board.Coordinate{Row: 0, Column: 2}},
				{Tile: tiles.NewTile('D', 1), Coordinate: board.Coordinate{Row: 0, Column: 3}},
				{Tile: tiles.NewTile('E', 1), Coordinate: board.Coordinate{Row: 0, Column: 4}},
				{Tile: tiles.NewTile('F', 1), Coordinate: board.Coordinate{Row: 0, Column: 5}},
				{Tile: tiles.NewTile('G', 1), Coordinate: board.Coordinate{Row: 0, Column: 6}},
				{Tile: tiles.NewTile('H', 1), Coordinate: board.Coordinate{Row: 0, Column: 7}},
			},
			result:        nil,
			expectedError: ErrTooManyTilesToPlace,
		},
		{
			name: "invalid placement",
			tiles: []board.TilePlacement{
				{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: -1, Column: -1}},
			},
			result:        nil,
			expectedError: engine.ErrValidatorInvalidCell(-1, -1),
		},
		{
			name: "invalid placement",
			tiles: []board.TilePlacement{
				{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 7, Column: 7}},
				{Tile: tiles.NewTile('B', 1), Coordinate: board.Coordinate{Row: 7, Column: 8}},
			},
			result: &board.Result{
				Score: 4, // (1+1)*2 (start effect)
				MainWord: board.Word{
					{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 7, Column: 7}, Locked: false, Effect: &board.StartEffect},
					{Tile: tiles.NewTile('B', 1), Coordinate: board.Coordinate{Row: 7, Column: 8}, Locked: false, Effect: nil},
				},
				AdjacentWords: []board.Word{},
			},
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defaultBoard, err := board.Default()
			if err != nil {
				t.Fatalf("Failed to create default board: %v", err)
			}
			game := &game{
				board: *defaultBoard,
			}
			m := New(game, []Player{}, nil, language)
			result, err := m.Validate(tt.tiles)
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}

			if !reflect.DeepEqual(result, tt.result) {
				t.Errorf("Expected result: %v, got: %v", tt.result, result)
			}
		})
	}
}

func TestSchmubble_ApplyMove(t *testing.T) {
	dictionary, err := language.NewDAWG("AB")
	if err != nil {
		t.Fatalf("Failed to build dictionary: %v", err)
	}

	language := &language.Language{
		Dictionary: dictionary,
	}

	tests := []struct {
		name            string
		playerID        int64
		isBot           bool
		move            Move
		game            Game
		players         []Player
		expectedPlayers []Player
		expectedBag     tiles.Bag
		expectedError   error
	}{
		{
			name:     "game state waiting for players",
			playerID: 1,
			isBot:    false,
			game: &game{
				currentPlayerIndex: 1,
				state:              GameStateWaitingForPlayers,
			},
			players: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			expectedPlayers: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			move: &move{
				moveType: MoveTypePass,
			},
			expectedError: ErrInvalidState,
		},
		{
			name:     "game state completed",
			playerID: 1,
			isBot:    false,
			game: &game{
				currentPlayerIndex: 1,
				state:              GameStateCompleted,
			},
			players: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			expectedPlayers: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			move: &move{
				moveType: MoveTypePass,
			},
			expectedError: ErrInvalidState,
		},
		{
			name:     "game state abandoned",
			playerID: 1,
			isBot:    false,
			game: &game{
				currentPlayerIndex: 1,
				state:              GameStateAbandoned,
			},
			players: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			expectedPlayers: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			move: &move{
				moveType: MoveTypePass,
			},
			expectedError: ErrInvalidState,
		},
		{
			name:     "player does not exist",
			playerID: 99,
			isBot:    false,
			game: &game{
				currentPlayerIndex: 1,
				state:              GameStateInProgress,
			},
			players: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			expectedPlayers: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			move: &move{
				moveType: MoveTypePass,
			},
			expectedError: ErrNotPlayersTurn,
		},
		{
			name:     "not players turn",
			playerID: 2,
			isBot:    true,
			game: &game{
				currentPlayerIndex: 1,
				state:              GameStateInProgress,
			},
			players: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			expectedPlayers: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			move: &move{
				moveType: MoveTypePass,
			},
			expectedError: ErrNotPlayersTurn,
		},
		{
			name:     "valid pass move",
			playerID: 1,
			isBot:    false,
			game: &game{
				currentPlayerIndex: 1,
				state:              GameStateInProgress,
				bag: tiles.Bag{
					tiles.NewTile('A', 1),
				},
			},
			players: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1, rack: tiles.Rack{tiles.NewTile('B', 1)}},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			move: &move{
				moveType: MoveTypePass,
			},
			expectedBag: tiles.Bag{
				tiles.NewTile('A', 1),
			},
			expectedPlayers: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1, rack: tiles.Rack{tiles.NewTile('B', 1)}},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			expectedError: nil,
		},
		{
			name:     "valid forfeit move",
			playerID: 1,
			isBot:    false,
			game: &game{
				currentPlayerIndex: 1,
				state:              GameStateInProgress,
				bag: tiles.Bag{
					tiles.NewTile('A', 1),
				},
			},
			players: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1, rack: tiles.Rack{tiles.NewTile('B', 1)}},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			move: &move{
				moveType: MoveTypeForfeit,
			},
			expectedBag: tiles.Bag{
				tiles.NewTile('A', 1),
			},
			expectedPlayers: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1, active: false, rack: tiles.Rack{tiles.NewTile('B', 1)}},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			expectedError: nil,
		},
		{
			name:     "valid exchange move",
			playerID: 1,
			isBot:    false,
			game: &game{
				currentPlayerIndex: 1,
				state:              GameStateInProgress,
				bag: tiles.Bag{
					tiles.NewTile('A', 1),
					tiles.NewTile('B', 1),
				},
			},
			players: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1, rack: tiles.Rack{tiles.NewTile('C', 1)}},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			move: &move{
				moveType: MoveTypeExchange,
				payload:  tiles.EncodeTiles([]tiles.Tile{tiles.NewTile('C', 1)}),
			},
			expectedBag: tiles.Bag{
				tiles.NewTile('B', 1),
				tiles.NewTile('C', 1),
			},
			expectedPlayers: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1, rack: tiles.Rack{tiles.NewTile('A', 1)}},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			expectedError: nil,
		},
		{
			name:     "valid place move",
			playerID: 1,
			isBot:    false,
			game: &game{
				currentPlayerIndex: 1,
				state:              GameStateInProgress,
				bag: tiles.Bag{
					tiles.NewTile('D', 1),
					tiles.NewTile('E', 1),
				},
				board: func() board.Board {
					b, err := board.Default()
					if err != nil {
						t.Fatalf("Failed to create default board: %v", err)
					}
					return *b
				}(),
			},
			players: []Player{
				&player{ID: 1, isBot: false, turnOrder: 1, rack: tiles.Rack{
					tiles.NewTile('A', 1),
					tiles.NewTile('B', 1),
				}},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			move: &move{
				moveType: MoveTypePlace,
				payload: board.EncodeTilePlacements([]board.TilePlacement{
					{Tile: tiles.NewTile('A', 1), Coordinate: board.Coordinate{Row: 7, Column: 7}},
					{Tile: tiles.NewTile('B', 1), Coordinate: board.Coordinate{Row: 7, Column: 8}},
				}),
			},
			// Bag should be empty after refilling player's rack
			expectedBag: tiles.Bag{},
			expectedPlayers: []Player{
				&player{
					ID:        1,
					isBot:     false,
					turnOrder: 1,
					// Player's score should be updated after placing tiles
					score: 4,
					// Player's rack should be refilled from the bag
					rack: tiles.Rack{
						tiles.NewTile('D', 1),
						tiles.NewTile('E', 1),
					},
				},
				&player{ID: 2, isBot: true, turnOrder: 2},
			},
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(tt.game, tt.players, nil, language)
			err := m.ApplyMove(tt.playerID, tt.isBot, tt.move)
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}
			if !reflect.DeepEqual(m.Game.GetBag(), tt.expectedBag) {
				t.Errorf("Expected bag: %v, got: %v", tt.expectedBag, m.Game.GetBag())
			}
			for i := range tt.players {
				if !reflect.DeepEqual(m.Players[i], tt.expectedPlayers[i]) {
					t.Errorf("Expected player %d: %v, got: %v", i, tt.expectedPlayers[i], m.Players[i])
				}
			}
			if !reflect.DeepEqual(tt.players, tt.expectedPlayers) {
				t.Errorf("Expected players: %v, got: %v", tt.expectedPlayers, tt.players)
			}
		})
	}

}

func TestSchmubble_Next(t *testing.T) {
	// This test can be expanded based on the turn progression logic
}
