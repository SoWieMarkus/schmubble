package engine

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/testlib"
	"github.com/SoWieMarkus/schmubble/core/visualizer"
)

func TestProcessor_NewProcessor(t *testing.T) {
	board := &board.Board{}
	language := &dictionary.Language{}
	processor := NewProcessor(board, language)

	if processor.board != board {
		t.Errorf("Expected board to be set correctly")
	}
	if processor.extractor == nil {
		t.Errorf("Expected extractor to be initialized")
	}
	if processor.validator == nil {
		t.Errorf("Expected validator to be initialized")
	}
	if processor.language == nil {
		t.Errorf("Expected language to be set correctly")
	}
}

func TestProcessor_Process(t *testing.T) {
	boardString := ".###.\n.....\n..S..\n.....\n.###."
	trie := dictionary.NewTrie()
	if err := trie.Insert("ABC"); err != nil {
		t.Fatalf("Failed to insert word into trie: %v", err)
	}
	if err := trie.Insert("CD"); err != nil {
		t.Fatalf("Failed to insert word into trie: %v", err)
	}
	mockLanguage := &dictionary.Language{
		Trie: &trie,
	}

	tests := []struct {
		name           string
		tilesOnBoard   []board.TilePlacement
		placements     []board.TilePlacement
		expectedResult *board.Result
		expectedError  error
	}{
		{
			name:          "no placements",
			placements:    []board.TilePlacement{},
			expectedError: ErrProcessorNoTilesToPlace,
		},
		{
			name: "placement out of range",
			placements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: -1, Column: -1},
				},
			},
			expectedError: ErrValidatorInvalidCell(-1, -1),
		},
		{
			name: "placement border",
			placements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 0, Column: 2},
				},
			},
			expectedError: ErrValidatorInvalidCell(0, 2),
		},
		{
			name: "cell not empty",
			placements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 2, Column: 2},
				},
				{
					Coordinate: board.Coordinate{Row: 2, Column: 3},
				},
			},
			tilesOnBoard: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'A'},
					Coordinate: board.Coordinate{Row: 2, Column: 2},
				},
			},
			expectedError: ErrValidatorInvalidCell(2, 2),
		},
		{
			name: "placement duplicates",
			placements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 1, Column: 1},
				},
				{
					Coordinate: board.Coordinate{Row: 1, Column: 1},
				},
			},
			expectedError: ErrValidatorDuplicatePlacement(1, 1),
		},
		{
			name: "placement no axis determined",
			placements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 1, Column: 1},
				},
				{
					Coordinate: board.Coordinate{Row: 2, Column: 2},
				},
			},
			expectedError: ErrValidatorPlacementsNotAligned,
		},
		{
			/*
			   .###.
			   .++..
			   ..S..
			   .....
			   .###.
			*/
			name: "does not cover start and no adjacent tiles",
			placements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 1, Column: 1},
				},
				{
					Coordinate: board.Coordinate{Row: 1, Column: 2},
				},
			},
			expectedError: ErrProcessorInvalidPlacement,
		},
		{
			/*
			   .###.
			   ...++
			   .AB..
			   .....
			   .###.
			*/
			name: "no adjacent tiles",
			placements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 1, Column: 3},
				},
				{
					Coordinate: board.Coordinate{Row: 1, Column: 4},
				},
			},
			tilesOnBoard: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'A'},
					Coordinate: board.Coordinate{Row: 2, Column: 1},
				},
				{
					Tile:       board.Tile{Letter: 'B'},
					Coordinate: board.Coordinate{Row: 2, Column: 2},
				},
			},
			expectedError: ErrProcessorInvalidPlacement,
		},
		{
			/*
			   .###.
			   .....
			   .A+.+
			   .....
			   .###.
			*/
			name: "tiles not contiguous",
			placements: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'B'},
					Coordinate: board.Coordinate{Row: 2, Column: 2},
				},
				{
					Tile:       board.Tile{Letter: 'C'},
					Coordinate: board.Coordinate{Row: 2, Column: 4},
				},
			},
			tilesOnBoard: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'A'},
					Coordinate: board.Coordinate{Row: 2, Column: 1},
				},
			},
			expectedError: ErrExtractorPlacementsNotContiguous,
		},
		{
			/*
			   .###.
			   .....
			   .A++
			   .....
			   .###.
			*/
			name: "illegal main word",
			placements: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'X'},
					Coordinate: board.Coordinate{Row: 2, Column: 2},
				},
				{
					Tile:       board.Tile{Letter: 'X'},
					Coordinate: board.Coordinate{Row: 2, Column: 3},
				},
			},
			tilesOnBoard: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'A'},
					Coordinate: board.Coordinate{Row: 2, Column: 1},
				},
			},
			expectedError: ErrProcessorInvalidWordFormed("AXX"),
		},
		{
			/*
			   .###.
			   ...X.
			   .A++
			   .....
			   .###.
			*/
			name: "illegal adjacent word",
			placements: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'B'},
					Coordinate: board.Coordinate{Row: 2, Column: 2},
				},
				{
					Tile:       board.Tile{Letter: 'C'},
					Coordinate: board.Coordinate{Row: 2, Column: 3},
				},
			},
			tilesOnBoard: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'A'},
					Coordinate: board.Coordinate{Row: 2, Column: 1},
				},
				{
					Tile:       board.Tile{Letter: 'X'},
					Coordinate: board.Coordinate{Row: 1, Column: 3},
				},
			},
			expectedError: ErrProcessorInvalidWordFormed("XC"),
		},
		{
			/*
			   .###.
			   ....
			   .+++
			   .....
			   .###.
			*/
			name: "valid placement with main and adjacent words",
			placements: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'A', Score: 1},
					Coordinate: board.Coordinate{Row: 2, Column: 1},
				},
				{
					Tile:       board.Tile{Letter: 'B', Score: 1},
					Coordinate: board.Coordinate{Row: 2, Column: 2},
				},
				{
					Tile:       board.Tile{Letter: 'C', Score: 1},
					Coordinate: board.Coordinate{Row: 2, Column: 3},
				},
			},
			tilesOnBoard:  []board.TilePlacement{},
			expectedError: nil,
			expectedResult: &board.Result{
				MainWord: board.Word{
					board.WordCell{
						Effect:     nil,
						Coordinate: board.Coordinate{Row: 2, Column: 1},
						Tile:       board.Tile{Letter: 'A', Score: 1},
						Locked:     false,
					},
					board.WordCell{
						Effect:     &board.StartEffect,
						Coordinate: board.Coordinate{Row: 2, Column: 2},
						Tile:       board.Tile{Letter: 'B', Score: 1},
						Locked:     false,
					},
					board.WordCell{
						Effect:     nil,
						Coordinate: board.Coordinate{Row: 2, Column: 3},
						Tile:       board.Tile{Letter: 'C', Score: 1},
						Locked:     false,
					},
				},
				AdjacentWords: []board.Word{},
				Score:         6,
			},
		},
		{
			/*
			   .###.
			   ....
			   .A++
			   ...D.
			   .###.
			*/
			name: "valid placement with main and adjacent words",
			placements: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'B', Score: 1},
					Coordinate: board.Coordinate{Row: 2, Column: 2},
				},
				{
					Tile:       board.Tile{Letter: 'C', Score: 1},
					Coordinate: board.Coordinate{Row: 2, Column: 3},
				},
			},
			tilesOnBoard: []board.TilePlacement{
				{
					Tile:       board.Tile{Letter: 'A', Score: 1},
					Coordinate: board.Coordinate{Row: 2, Column: 1},
				},
				{
					Tile:       board.Tile{Letter: 'D', Score: 2},
					Coordinate: board.Coordinate{Row: 3, Column: 3},
				},
			},
			expectedError: nil,
			expectedResult: &board.Result{
				MainWord: board.Word{
					board.WordCell{
						Effect:     nil,
						Coordinate: board.Coordinate{Row: 2, Column: 1},
						Tile:       board.Tile{Letter: 'A', Score: 1},
						Locked:     true,
					},
					board.WordCell{
						Effect:     &board.StartEffect,
						Coordinate: board.Coordinate{Row: 2, Column: 2},
						Tile:       board.Tile{Letter: 'B', Score: 1},
						Locked:     false,
					},
					board.WordCell{
						Effect:     nil,
						Coordinate: board.Coordinate{Row: 2, Column: 3},
						Tile:       board.Tile{Letter: 'C', Score: 1},
						Locked:     false,
					},
				},
				AdjacentWords: []board.Word{
					{
						board.WordCell{
							Effect:     nil,
							Coordinate: board.Coordinate{Row: 2, Column: 3},
							Tile:       board.Tile{Letter: 'C', Score: 1},
							Locked:     false,
						},
						board.WordCell{
							Effect:     nil,
							Coordinate: board.Coordinate{Row: 3, Column: 3},
							Tile:       board.Tile{Letter: 'D', Score: 2},
							Locked:     true,
						},
					},
				},
				Score: 9,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board, err := board.FromString(boardString)
			if err != nil {
				t.Fatalf("Failed to create board: %v", err)
			}
			if err := board.SetTile(tt.tilesOnBoard...); err != nil {
				t.Fatalf("Failed to place initial tiles on board: %v", err)
			}

			processor := NewProcessor(board, mockLanguage)
			result, err := processor.Process(tt.placements)
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("Process() error = %v, expectedError %v", err, tt.expectedError)
				visualizer := visualizer.NewConsoleRenderer(
					board,
					tt.placements,
					visualizer.VisualizerOptions{
						ShowEffects: true,
						BorderCell:  '█',
						ColorTheme:  visualizer.DefaultColorTheme(),
					})
				renderedBoard, _ := visualizer.Render()
				t.Logf("Board State:\n%s", renderedBoard)
				t.Errorf("Expected error %v, got %v", tt.expectedError, err)
			}

			if !reflect.DeepEqual(result, tt.expectedResult) {
				t.Errorf("Process() result = %v, expectedResult %v", result, tt.expectedResult)
			}
		})
	}
}
