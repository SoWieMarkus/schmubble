package schmubble

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/testlib"
	"github.com/SoWieMarkus/schmubble/core/tiles"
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
			expectedError:   errInvalidState,
			expectedState:   GameStateAbandoned,
		},
		{
			name: "wrong game state completed",
			game: &game{
				state: GameStateCompleted,
			},
			players:         []Player{},
			expectedPlayers: []Player{},
			expectedError:   errInvalidState,
			expectedState:   GameStateCompleted,
		},
		{
			name: "wrong game state in progress",
			game: &game{
				state: GameStateInProgress,
			},
			players:         []Player{},
			expectedPlayers: []Player{},
			expectedError:   errInvalidState,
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
			expectedError: errNotAllPlayersReady,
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
				&player{ID: 1, ready: true},
				&player{ID: 2, ready: true},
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
				&player{ID: 1, forfeited: false},
				&player{ID: 2, forfeited: false},
			},
			expectedActive: 2,
		},
		{
			name: "some forfeited players",
			players: []Player{
				&player{ID: 1, forfeited: false},
				&player{ID: 2, forfeited: true},
				&player{ID: 3, forfeited: false},
			},
			expectedActive: 2,
		},
		{
			name: "all forfeited players",
			players: []Player{
				&player{ID: 1, forfeited: true},
				&player{ID: 2, forfeited: true},
			},
			expectedActive: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schmubble := NewSchmubbleGame(&game{}, tt.players, nil, &dictionary.Language{})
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
			expectedError: errFinishRemainingTilesInBag,
		},
		{
			name: "no player with empty rack",
			bag:  tiles.Bag{},
			players: []Player{
				&player{ID: 1, rack: tiles.Rack{tiles.NewTile('B', 1)}},
				&player{ID: 2, rack: tiles.Rack{tiles.NewTile('C', 1)}},
			},
			expectedError: errFinishNoPlayerEmptiedRack,
		},
		{
			name: "player with empty rack",
			bag:  tiles.Bag{},
			players: []Player{
				&player{ID: 1, rack: tiles.Rack{}},
				&player{ID: 2, rack: tiles.Rack{tiles.NewTile('C', 1)}},
			},
			expectedError: nil,
		},
		{
			name: "ignore forfeited player with empty rack",
			bag:  tiles.Bag{},
			players: []Player{
				&player{ID: 1, rack: tiles.Rack{tiles.Joker()}},
				&player{ID: 2, rack: tiles.Rack{tiles.NewTile('C', 1)}},
				&player{ID: 3, rack: tiles.Rack{}, forfeited: true},
			},
			expectedError: errFinishNoPlayerEmptiedRack,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schmubble := NewSchmubbleGame(&game{bag: tt.bag}, tt.players, nil, &dictionary.Language{})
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
				&player{ID: 1},
				&player{ID: 2},
			},
			moves: []Move{
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypeForfeit},
				&move{moveType: MoveTypePass},
			},
			expectedError: errFinishNotEnoughConsecutiveMoves,
		},
		{
			name: "enough moves but not all passes or forfeits",
			players: []Player{
				&player{ID: 1},
				&player{ID: 2},
			},
			moves: []Move{
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypePlace},
				&move{moveType: MoveTypePass},
				&move{moveType: MoveTypeForfeit},
			},
			expectedError: errFinishLastMovesNotAllPassesOrForfeits,
		},
		{
			name: "enough moves all passes",
			players: []Player{
				&player{ID: 1},
				&player{ID: 2},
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
				&player{ID: 1},
				&player{ID: 2},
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
				&player{ID: 1},
				&player{ID: 2},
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
			schmubble := NewSchmubbleGame(&game{}, tt.players, tt.moves, &dictionary.Language{})
			err := schmubble.checkFinishByConsecutivePasses()
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Expected error: %v, got: %v", tt.expectedError, err)
			}
		})
	}
}

func TestSchmubble_GetID(t *testing.T) {
	gameID := int64(42)
	schmubble := NewSchmubbleGame(&game{id: gameID}, []Player{}, nil, &dictionary.Language{})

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
