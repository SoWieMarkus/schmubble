package engine

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/testlib"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
	"github.com/SoWieMarkus/schmubble/pkg/visualizer"
)

func getWordCell(score int, letter rune, coordinate board.Coordinate, locked bool) board.WordCell {
	return board.WordCell{
		Coordinate: coordinate,
		Tile:       tiles.Tile{Letter: letter, Score: score},
		Effect:     nil,
		Locked:     locked,
	}
}

func getTilePlacement(score int, letter rune, coordinate board.Coordinate) board.TilePlacement {
	return board.TilePlacement{
		Tile: tiles.Tile{
			Letter: letter,
			Score:  score,
		},
		Coordinate: coordinate,
	}
}

func TestExtractor_GetPrefix(t *testing.T) {
	boardPattern := ".....\n.....\n.....\n#....\n....."

	tests := []struct {
		name          string
		startCoord    board.Coordinate
		axis          board.Axis
		tilesOnBoard  []board.TilePlacement
		expectedCells []board.WordCell
	}{
		{
			/*
				...E.
				...D.
				ABC*.
				#....
				.....
			*/
			name:       "get horizontal prefix ABC",
			startCoord: board.Coordinate{Row: 2, Column: 3},
			axis:       board.Horizontal(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 0}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 2, Column: 1}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 2, Column: 2}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 0, Column: 3}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 1, Column: 3}),
			},
			expectedCells: []board.WordCell{
				getWordCell(1, 'A', board.Coordinate{Row: 2, Column: 0}, true),
				getWordCell(1, 'B', board.Coordinate{Row: 2, Column: 1}, true),
				getWordCell(1, 'C', board.Coordinate{Row: 2, Column: 2}, true),
			},
		},
		{
			/*
				...E.
				...D.
				ABC*.
				#....
				.....
			*/
			name:       "get horizontal prefix DE",
			startCoord: board.Coordinate{Row: 2, Column: 3},
			axis:       board.Vertical(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 0}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 2, Column: 1}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 2, Column: 2}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 0, Column: 3}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 1, Column: 3}),
			},
			expectedCells: []board.WordCell{
				getWordCell(1, 'E', board.Coordinate{Row: 0, Column: 3}, true),
				getWordCell(1, 'D', board.Coordinate{Row: 1, Column: 3}, true),
			},
		},
		{
			/*
				.....
				...E.
				...D.
				#AB*.
				.....
			*/
			name:       "get vertical prefix DE with empty cell before",
			startCoord: board.Coordinate{Row: 3, Column: 3},
			axis:       board.Vertical(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'E', board.Coordinate{Row: 1, Column: 3}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 2, Column: 3}),
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 1}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 2}),
			},
			expectedCells: []board.WordCell{
				getWordCell(1, 'E', board.Coordinate{Row: 1, Column: 3}, true),
				getWordCell(1, 'D', board.Coordinate{Row: 2, Column: 3}, true),
			},
		},
		{
			/*
				.....
				...E.
				...D.
				#AB*.
				.....
			*/
			name:       "get horizontal prefix AB with border cell before",
			startCoord: board.Coordinate{Row: 3, Column: 3},
			axis:       board.Horizontal(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'E', board.Coordinate{Row: 1, Column: 3}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 2, Column: 3}),
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 1}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 2}),
			},
			expectedCells: []board.WordCell{
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 1}, true),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 2}, true),
			},
		},
		{
			/*
				.....
				.....
				A.AB*
				#....
				.....
			*/
			name:       "get horizontal prefix DE with array border before",
			startCoord: board.Coordinate{Row: 2, Column: 4},
			axis:       board.Horizontal(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 0}),
				getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 2, Column: 3}),
			},
			expectedCells: []board.WordCell{
				getWordCell(1, 'A', board.Coordinate{Row: 2, Column: 2}, true),
				getWordCell(1, 'B', board.Coordinate{Row: 2, Column: 3}, true),
			},
		},
		{
			/*
				.....
				.....
				.....
				#....
				.....
			*/
			name:          "no tiles horizontally",
			startCoord:    board.Coordinate{Row: 0, Column: 0},
			axis:          board.Horizontal(),
			expectedCells: board.Word{},
		},
		{
			/*
				.....
				.....
				.....
				#....
				.....
			*/
			name:          "no tiles vertically",
			startCoord:    board.Coordinate{Row: 0, Column: 0},
			axis:          board.Vertical(),
			expectedCells: board.Word{},
		},
		{
			/*
				.....
				.....
				.A*..
				#....
				.....
			*/
			name:       "no vertical adjacent tiles vertical",
			startCoord: board.Coordinate{Row: 2, Column: 2},
			axis:       board.Vertical(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 1}),
			},
			expectedCells: board.Word{},
		},
		{
			/*
				.....
				..A..
				..*..
				#....
				.....
			*/
			name:       "no vertical adjacent tiles horizontal",
			startCoord: board.Coordinate{Row: 2, Column: 2},
			axis:       board.Horizontal(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 1, Column: 2}),
			},
			expectedCells: []board.WordCell{},
		},
		{
			/*
				.....
				.....
				.....
				#*...
				.....
			*/
			name:          "border horizontal",
			startCoord:    board.Coordinate{Row: 3, Column: 1},
			axis:          board.Horizontal(),
			expectedCells: []board.WordCell{},
		},
		{
			/*
				.....
				.....
				.....
				#....
				*....
			*/
			name:          "border vertical",
			startCoord:    board.Coordinate{Row: 4, Column: 0},
			axis:          board.Vertical(),
			expectedCells: []board.WordCell{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := board.FromString(boardPattern)
			if err != nil {
				t.Fatalf("Failed to create board from pattern: %v", err)
			}
			// Place tiles on the board
			if err := b.SetTile(tt.tilesOnBoard...); err != nil {
				t.Fatalf("Failed to set tiles on board: %v", err)
			}

			extractor := NewExtractor(b)
			prefix := extractor.GetPrefix(tt.startCoord, tt.axis)

			if !reflect.DeepEqual(prefix, tt.expectedCells) {
				visualizer := visualizer.NewConsoleRenderer(
					b,
					[]board.TilePlacement{
						{Coordinate: tt.startCoord, Tile: tiles.NewTile('*', 0)},
					},
					visualizer.VisualizerOptions{
						ShowEffects: true,
						BorderCell:  '█',
						ColorTheme:  visualizer.DefaultColorTheme(),
					})
				renderedBoard, _ := visualizer.Render()
				t.Logf("Board State:\n%s", renderedBoard)

				t.Errorf("Expected prefix cells %v, got %v", tt.expectedCells, prefix)
			}
		})
	}
}

func TestExtractor_GetSuffix(t *testing.T) {
	boardPattern := "....#\n.....\n.....\n.....\n....."

	tests := []struct {
		name          string
		startCoord    board.Coordinate
		axis          board.Axis
		tilesOnBoard  []board.TilePlacement
		expectedCells []board.WordCell
	}{
		{
			/*
				....#
				.*ABC
				.D...
				.E...
				.....
			*/
			name:       "get horizontal suffix ABC",
			startCoord: board.Coordinate{Row: 1, Column: 1},
			axis:       board.Horizontal(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 1, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 1, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 1, Column: 4}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 2, Column: 1}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 3, Column: 1}),
			},
			expectedCells: []board.WordCell{
				getWordCell(1, 'A', board.Coordinate{Row: 1, Column: 2}, true),
				getWordCell(1, 'B', board.Coordinate{Row: 1, Column: 3}, true),
				getWordCell(1, 'C', board.Coordinate{Row: 1, Column: 4}, true),
			},
		},
		{
			/*
				....#
				.*ABC
				.D...
				.E...
				.....
			*/
			name:       "get vertical suffix DE",
			startCoord: board.Coordinate{Row: 1, Column: 1},
			axis:       board.Vertical(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 1, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 1, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 1, Column: 4}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 2, Column: 1}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 3, Column: 1}),
			},
			expectedCells: []board.WordCell{
				getWordCell(1, 'D', board.Coordinate{Row: 2, Column: 1}, true),
				getWordCell(1, 'E', board.Coordinate{Row: 3, Column: 1}, true),
			},
		},
		{
			/*
				....#
				.*ABC
				.D...
				.E...
				.....
			*/
			name:       "get vertical suffix DE",
			startCoord: board.Coordinate{Row: 1, Column: 1},
			axis:       board.Vertical(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 1, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 1, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 1, Column: 4}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 2, Column: 1}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 3, Column: 1}),
			},
			expectedCells: []board.WordCell{
				getWordCell(1, 'D', board.Coordinate{Row: 2, Column: 1}, true),
				getWordCell(1, 'E', board.Coordinate{Row: 3, Column: 1}, true),
			},
		},
		{
			/*
				.*AB#
				.C...
				.D...
				.E...
				.F...
			*/
			name:       "get horizontal suffix AB with border cell after",
			startCoord: board.Coordinate{Row: 0, Column: 1},
			axis:       board.Horizontal(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 0, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 0, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 1, Column: 1}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 2, Column: 1}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 3, Column: 1}),
				getTilePlacement(1, 'F', board.Coordinate{Row: 4, Column: 1}),
			},
			expectedCells: []board.WordCell{
				getWordCell(1, 'A', board.Coordinate{Row: 0, Column: 2}, true),
				getWordCell(1, 'B', board.Coordinate{Row: 0, Column: 3}, true),
			},
		},
		{
			/*
				.*AB#
				.C...
				.D...
				.E...
				.F...
			*/
			name:       "get vertical suffix CDFE with array border after",
			startCoord: board.Coordinate{Row: 0, Column: 1},
			axis:       board.Vertical(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 0, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 0, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 1, Column: 1}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 2, Column: 1}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 3, Column: 1}),
				getTilePlacement(1, 'F', board.Coordinate{Row: 4, Column: 1}),
			},
			expectedCells: []board.WordCell{
				getWordCell(1, 'C', board.Coordinate{Row: 1, Column: 1}, true),
				getWordCell(1, 'D', board.Coordinate{Row: 2, Column: 1}, true),
				getWordCell(1, 'E', board.Coordinate{Row: 3, Column: 1}, true),
				getWordCell(1, 'F', board.Coordinate{Row: 4, Column: 1}, true),
			},
		},
		{
			/*
				....#
				.....
				.....
				.....
				.....
			*/
			name:          "no tiles horizontally",
			startCoord:    board.Coordinate{Row: 4, Column: 4},
			axis:          board.Horizontal(),
			expectedCells: []board.WordCell{},
		},
		{
			/*
				....#
				.....
				.....
				.....
				.....
			*/
			name:          "no tiles vertically",
			startCoord:    board.Coordinate{Row: 4, Column: 4},
			axis:          board.Vertical(),
			expectedCells: []board.WordCell{},
		},
		{
			/*
				.....
				.....
				..*A.
				#....
				.....
			*/
			name:       "no vertical adjacent tiles vertical",
			startCoord: board.Coordinate{Row: 2, Column: 2},
			axis:       board.Vertical(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 3}),
			},
			expectedCells: []board.WordCell{},
		},
		{
			/*
				.....
				.....
				..*..
				#.A..
				.....
			*/
			name:       "no vertical adjacent tiles horizontal",
			startCoord: board.Coordinate{Row: 2, Column: 2},
			axis:       board.Horizontal(),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 2}),
			},
			expectedCells: []board.WordCell{},
		},
		{
			/*
				...*#
				.....
				.....
				.....
				.....
			*/
			name:          "border horizontal",
			startCoord:    board.Coordinate{Row: 0, Column: 3},
			axis:          board.Horizontal(),
			expectedCells: []board.WordCell{},
		},
		{
			/*
				....#
				....*
				.....
				.....
				.....
			*/
			name:          "border vertical",
			startCoord:    board.Coordinate{Row: 1, Column: 4},
			axis:          board.Vertical(),
			expectedCells: []board.WordCell{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := board.FromString(boardPattern)
			if err != nil {
				t.Fatalf("Failed to create board from pattern: %v", err)
			}
			// Place tiles on the board
			if err := b.SetTile(tt.tilesOnBoard...); err != nil {
				t.Fatalf("Failed to set tiles on board: %v", err)
			}

			extractor := NewExtractor(b)
			suffix := extractor.GetSuffix(tt.startCoord, tt.axis)

			if !reflect.DeepEqual(suffix, tt.expectedCells) {
				visualizer := visualizer.NewConsoleRenderer(
					b,
					[]board.TilePlacement{
						{Coordinate: tt.startCoord, Tile: tiles.NewTile('*', 0)},
					},
					visualizer.VisualizerOptions{
						ShowEffects: true,
						BorderCell:  '█',
						ColorTheme:  visualizer.DefaultColorTheme(),
					})
				renderedBoard, _ := visualizer.Render()
				t.Logf("Board State:\n%s", renderedBoard)

				t.Errorf("Expected suffix cells %v, got %v", tt.expectedCells, suffix)
			}
		})
	}
}

func TestExtractor_ExtractAdjacentWord(t *testing.T) {
	boardPattern := ".....\n.....\n.....\n.....\n....."
	//boardPatternWithEffects := "..2..\n..3..\n.....\n..4..\n..2.."

	tests := []struct {
		name         string
		board        string
		tilesOnBoard []board.TilePlacement
		newTile      board.TilePlacement
		mainWordAxis board.Axis
		expectedWord *board.Word
	}{
		{
			name:         "empty board",
			board:        boardPattern,
			newTile:      getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 2}),
			mainWordAxis: board.Horizontal(),
			expectedWord: nil,
		},
		{
			/*
				.....
				.....
				..*BC
				.....
				.....
			*/
			name:    "no prefix horizontal",
			board:   boardPattern,
			newTile: getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 2}),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(2, 'B', board.Coordinate{Row: 2, Column: 3}),
				getTilePlacement(3, 'C', board.Coordinate{Row: 2, Column: 4}),
			},
			mainWordAxis: board.Vertical(),
			expectedWord: &board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 2, Column: 2}, false),
				getWordCell(2, 'B', board.Coordinate{Row: 2, Column: 3}, true),
				getWordCell(3, 'C', board.Coordinate{Row: 2, Column: 4}, true),
			},
		},
		{
			/*
				.....
				.....
				AB*..
				.....
				.....
			*/
			name:    "no suffix horizontal",
			board:   boardPattern,
			newTile: getTilePlacement(3, 'C', board.Coordinate{Row: 2, Column: 2}),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 0}),
				getTilePlacement(2, 'B', board.Coordinate{Row: 2, Column: 1}),
			},
			mainWordAxis: board.Vertical(),
			expectedWord: &board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 2, Column: 0}, true),
				getWordCell(2, 'B', board.Coordinate{Row: 2, Column: 1}, true),
				getWordCell(3, 'C', board.Coordinate{Row: 2, Column: 2}, false),
			},
		},
		{
			/*
				.....
				.....
				AB*DE
				.....
				.....
			*/
			name:    "prefix and suffix horizontal",
			board:   boardPattern,
			newTile: getTilePlacement(3, 'C', board.Coordinate{Row: 2, Column: 2}),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 0}),
				getTilePlacement(2, 'B', board.Coordinate{Row: 2, Column: 1}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 2, Column: 3}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 2, Column: 4}),
			},
			mainWordAxis: board.Vertical(),
			expectedWord: &board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 2, Column: 0}, true),
				getWordCell(2, 'B', board.Coordinate{Row: 2, Column: 1}, true),
				getWordCell(3, 'C', board.Coordinate{Row: 2, Column: 2}, false),
				getWordCell(1, 'D', board.Coordinate{Row: 2, Column: 3}, true),
				getWordCell(1, 'E', board.Coordinate{Row: 2, Column: 4}, true),
			},
		},
		{
			/*
				.....
				.....
				..*..
				..B..
				..C..
			*/
			name:    "no prefix vertical",
			board:   boardPattern,
			newTile: getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 2}),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(2, 'B', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(3, 'C', board.Coordinate{Row: 4, Column: 2}),
			},
			mainWordAxis: board.Horizontal(),
			expectedWord: &board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 2, Column: 2}, false),
				getWordCell(2, 'B', board.Coordinate{Row: 3, Column: 2}, true),
				getWordCell(3, 'C', board.Coordinate{Row: 4, Column: 2}, true),
			},
		},
		{
			/*
				..A..
				..B..
				..*..
				.....
				.....
			*/
			name:    "no suffix vertical",
			board:   boardPattern,
			newTile: getTilePlacement(3, 'C', board.Coordinate{Row: 2, Column: 2}),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 0, Column: 2}),
				getTilePlacement(2, 'B', board.Coordinate{Row: 1, Column: 2}),
			},
			mainWordAxis: board.Horizontal(),
			expectedWord: &board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 0, Column: 2}, true),
				getWordCell(2, 'B', board.Coordinate{Row: 1, Column: 2}, true),
				getWordCell(3, 'C', board.Coordinate{Row: 2, Column: 2}, false),
			},
		},
		{
			/*
				..A..
				..B..
				..*..
				..D..
				..E..
			*/
			name:    "prefix and suffix vertical",
			board:   boardPattern,
			newTile: getTilePlacement(3, 'C', board.Coordinate{Row: 2, Column: 2}),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 0, Column: 2}),
				getTilePlacement(2, 'B', board.Coordinate{Row: 1, Column: 2}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 4, Column: 2}),
			},
			mainWordAxis: board.Horizontal(),
			expectedWord: &board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 0, Column: 2}, true),
				getWordCell(2, 'B', board.Coordinate{Row: 1, Column: 2}, true),
				getWordCell(3, 'C', board.Coordinate{Row: 2, Column: 2}, false),
				getWordCell(1, 'D', board.Coordinate{Row: 3, Column: 2}, true),
				getWordCell(1, 'E', board.Coordinate{Row: 4, Column: 2}, true),
			},
		},
		{
			/*
				..A..
				..B..
				FF*FF
				..D..
				..E..
			*/
			name:    "prefix and suffix vertical and horizontal but want vertical",
			board:   boardPattern,
			newTile: getTilePlacement(3, 'C', board.Coordinate{Row: 2, Column: 2}),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 0, Column: 2}),
				getTilePlacement(2, 'B', board.Coordinate{Row: 1, Column: 2}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 4, Column: 2}),
				getTilePlacement(4, 'F', board.Coordinate{Row: 2, Column: 0}),
				getTilePlacement(4, 'F', board.Coordinate{Row: 2, Column: 1}),
				getTilePlacement(4, 'F', board.Coordinate{Row: 2, Column: 3}),
				getTilePlacement(4, 'F', board.Coordinate{Row: 2, Column: 4}),
			},
			mainWordAxis: board.Horizontal(),
			expectedWord: &board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 0, Column: 2}, true),
				getWordCell(2, 'B', board.Coordinate{Row: 1, Column: 2}, true),
				getWordCell(3, 'C', board.Coordinate{Row: 2, Column: 2}, false),
				getWordCell(1, 'D', board.Coordinate{Row: 3, Column: 2}, true),
				getWordCell(1, 'E', board.Coordinate{Row: 4, Column: 2}, true),
			},
		},
		{
			/*
				..A..
				..B..
				FF*FF
				..D..
				..E..
			*/
			name:    "prefix and suffix vertical and horizontal but want horizontal",
			board:   boardPattern,
			newTile: getTilePlacement(3, 'C', board.Coordinate{Row: 2, Column: 2}),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 0, Column: 2}),
				getTilePlacement(2, 'B', board.Coordinate{Row: 1, Column: 2}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 4, Column: 2}),
				getTilePlacement(4, 'F', board.Coordinate{Row: 2, Column: 0}),
				getTilePlacement(4, 'F', board.Coordinate{Row: 2, Column: 1}),
				getTilePlacement(4, 'F', board.Coordinate{Row: 2, Column: 3}),
				getTilePlacement(4, 'F', board.Coordinate{Row: 2, Column: 4}),
			},
			mainWordAxis: board.Vertical(),
			expectedWord: &board.Word{
				getWordCell(4, 'F', board.Coordinate{Row: 2, Column: 0}, true),
				getWordCell(4, 'F', board.Coordinate{Row: 2, Column: 1}, true),
				getWordCell(3, 'C', board.Coordinate{Row: 2, Column: 2}, false),
				getWordCell(4, 'F', board.Coordinate{Row: 2, Column: 3}, true),
				getWordCell(4, 'F', board.Coordinate{Row: 2, Column: 4}, true),
			},
		},
		{
			/*
				.....
				.....
				.*A..
				..B..
				..C..
			*/
			name:    "no adjacent word since",
			board:   boardPattern,
			newTile: getTilePlacement(3, 'C', board.Coordinate{Row: 2, Column: 1}),
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 2}),
				getTilePlacement(2, 'B', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(3, 'C', board.Coordinate{Row: 4, Column: 2}),
			},
			mainWordAxis: board.Horizontal(),
			expectedWord: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := board.FromString(tt.board)
			if err != nil {
				t.Fatalf("Failed to create board from pattern: %v", err)
			}
			// Place tiles on the board
			if err := b.SetTile(tt.tilesOnBoard...); err != nil {
				t.Fatalf("Failed to set tiles on board: %v", err)
			}

			extractor := NewExtractor(b)
			word := extractor.ExtractAdjacentWord(tt.newTile, tt.mainWordAxis)

			if !reflect.DeepEqual(word, tt.expectedWord) {
				visualizer := visualizer.NewConsoleRenderer(
					b,
					[]board.TilePlacement{
						tt.newTile,
					},
					visualizer.VisualizerOptions{
						ShowEffects: true,
						BorderCell:  '█',
						ColorTheme:  visualizer.DefaultColorTheme(),
					})
				renderedBoard, _ := visualizer.Render()
				t.Logf("Board State:\n%s", renderedBoard)
				t.Errorf("Expected adjacent word %v, got %v", tt.expectedWord, word)
			}
		})
	}
}

func TestExtractor_ExtractMainWord(t *testing.T) {
	boardPattern := ".......\n.......\n.......\n.......\n.......\n.......\n......."

	tests := []struct {
		name          string
		tilesOnBoard  []board.TilePlacement
		newTiles      []board.TilePlacement
		axis          board.Axis
		expectedWord  board.Word
		expectedError error
	}{
		{
			/*
				.......
				.......
				.......
				.......
				.......
				.......
				.......
			*/
			name:          "no placements",
			newTiles:      []board.TilePlacement{},
			axis:          board.Horizontal(),
			expectedWord:  board.Word{},
			expectedError: ErrExtractorNoWordFormed,
		},
		{
			/*
				.......
				.......
				.......
				...*...
				.......
				.......
				.......
			*/
			name: "one placement",
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 3}),
			},
			axis:          board.Horizontal(),
			expectedWord:  board.Word{},
			expectedError: ErrExtractorNoWordFormed,
		},
		{
			/*
				.......
				.......
				.......
				..***..
				.......
				.......
				.......
			*/
			name: "unsorted placement",
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 4}),
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 3}),
			},
			axis: board.Horizontal(),
			expectedWord: board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 2}, false),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 3}, false),
				getWordCell(1, 'C', board.Coordinate{Row: 3, Column: 4}, false),
			},
			expectedError: nil,
		},
		{
			/*
				.......
				.......
				.......
				.*.**..
				.......
				.......
				.......
			*/
			name: "unsorted placement",
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 1}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 4}),
			},
			axis:          board.Horizontal(),
			expectedWord:  board.Word{},
			expectedError: ErrExtractorPlacementsNotContiguous,
		},
		{
			/*
				.......
				.......
				.......
				..***..
				.......
				.......
				.......
			*/
			name: "horizontal main word ABC",
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 4}),
			},
			axis: board.Horizontal(),
			expectedWord: board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 2}, false),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 3}, false),
				getWordCell(1, 'C', board.Coordinate{Row: 3, Column: 4}, false),
			},
		},
		{
			/*
				.......
				.......
				.......
				..***AB
				.......
				.......
				.......
			*/
			name: "horizontal main word ABCAB with existing suffix",
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 5}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 6}),
			},
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 4}),
			},
			axis: board.Horizontal(),
			expectedWord: board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 2}, false),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 3}, false),
				getWordCell(1, 'C', board.Coordinate{Row: 3, Column: 4}, false),
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 5}, true),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 6}, true),
			},
		},
		{
			/*
				.......
				.......
				.......
				AB***..
				.......
				.......
				.......
			*/
			name: "horizontal main word ABABC with existing prefix",
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 0}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 1}),
			},
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 4}),
			},
			axis: board.Horizontal(),
			expectedWord: board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 0}, true),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 1}, true),
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 2}, false),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 3}, false),
				getWordCell(1, 'C', board.Coordinate{Row: 3, Column: 4}, false),
			},
		},
		{
			/*
				.......
				.......
				.......
				AB***..
				.......
				.......
				.......
			*/
			name: "horizontal main word ABABCAB with existing prefix and suffix",
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 0}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 1}),
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 5}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 6}),
			},
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 4}),
			},
			axis: board.Horizontal(),
			expectedWord: board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 0}, true),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 1}, true),
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 2}, false),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 3}, false),
				getWordCell(1, 'C', board.Coordinate{Row: 3, Column: 4}, false),
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 5}, true),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 6}, true),
			},
		},
		{
			/*
				.......
				.......
				.......
				A*B*C*D
				.......
				.......
				.......
			*/
			name: "horizontal main word AEBFCGD with scattered tiles",
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 0}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 4}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 3, Column: 6}),
			},
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'F', board.Coordinate{Row: 3, Column: 1}),
				getTilePlacement(1, 'G', board.Coordinate{Row: 3, Column: 3}),
				getTilePlacement(1, 'H', board.Coordinate{Row: 3, Column: 5}),
			},
			axis: board.Horizontal(),
			expectedWord: board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 0}, true),
				getWordCell(1, 'F', board.Coordinate{Row: 3, Column: 1}, false),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 2}, true),
				getWordCell(1, 'G', board.Coordinate{Row: 3, Column: 3}, false),
				getWordCell(1, 'C', board.Coordinate{Row: 3, Column: 4}, true),
				getWordCell(1, 'H', board.Coordinate{Row: 3, Column: 5}, false),
				getWordCell(1, 'D', board.Coordinate{Row: 3, Column: 6}, true),
			},
		},
		{
			/*
				.......
				.......
				.......
				A*BCD*E
				.......
				.......
				.......
			*/
			name: "horizontal main word AFBCDGE with scattered tiles missing one in the middle",
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 0}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 3}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 3, Column: 4}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 3, Column: 6}),
			},
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'F', board.Coordinate{Row: 3, Column: 1}),
				getTilePlacement(1, 'G', board.Coordinate{Row: 3, Column: 5}),
			},
			axis: board.Horizontal(),
			expectedWord: board.Word{
				getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 0}, true),
				getWordCell(1, 'F', board.Coordinate{Row: 3, Column: 1}, false),
				getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 2}, true),
				getWordCell(1, 'C', board.Coordinate{Row: 3, Column: 3}, true),
				getWordCell(1, 'D', board.Coordinate{Row: 3, Column: 4}, true),
				getWordCell(1, 'G', board.Coordinate{Row: 3, Column: 5}, false),
				getWordCell(1, 'E', board.Coordinate{Row: 3, Column: 6}, true),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := board.FromString(boardPattern)
			if err != nil {
				t.Fatalf("Failed to create board from pattern: %v", err)
			}
			// Place tiles on the board
			if err := b.SetTile(tt.tilesOnBoard...); err != nil {
				t.Fatalf("Failed to set tiles on board: %v", err)
			}

			extractor := NewExtractor(b)
			word, err := extractor.ExtractMainWord(tt.newTiles, tt.axis)
			if !testlib.CompareErrors(err, tt.expectedError) {
				visualizer := visualizer.NewConsoleRenderer(
					b,
					tt.newTiles,
					visualizer.VisualizerOptions{
						ShowEffects: true,
						BorderCell:  '█',
						ColorTheme:  visualizer.DefaultColorTheme(),
					})
				renderedBoard, _ := visualizer.Render()
				t.Logf("Board State:\n%s", renderedBoard)
				t.Errorf("Expected error %v, got %v", tt.expectedError, err)
			}
			if !reflect.DeepEqual(word, tt.expectedWord) {
				visualizer := visualizer.NewConsoleRenderer(
					b,
					tt.newTiles,
					visualizer.VisualizerOptions{
						ShowEffects: true,
						BorderCell:  '█',
						ColorTheme:  visualizer.DefaultColorTheme(),
					})
				renderedBoard, _ := visualizer.Render()
				t.Logf("Board State:\n%s", renderedBoard)
				t.Errorf("Expected main word %v, got %v", tt.expectedWord, word)
			}
		})
	}
}

func TestExtractor_ExtractAllAdjacentWords(t *testing.T) {
	boardPattern := ".......\n.......\n.......\n.......\n.......\n.......\n......."

	tests := []struct {
		name             string
		tilesOnBoard     []board.TilePlacement
		newTiles         []board.TilePlacement
		mainWordAxis     board.Axis
		expectedAdjacent []board.Word
	}{
		{
			/*
				.......
				.......
				.......
				..+++..
				.......
				.......
				.......
			*/
			name: "empty board",
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 4}),
			},
			mainWordAxis:     board.Horizontal(),
			expectedAdjacent: []board.Word{},
		},
		{
			/*
				.......
				.......
				.......
				..+++A.
				.....B.
				.....C.
				.......
			*/
			name: "no adjacent words",
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 5}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 4, Column: 5}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 5, Column: 5}),
			},
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 4}),
			},
			mainWordAxis:     board.Horizontal(),
			expectedAdjacent: []board.Word{},
		},
		{
			/*
				.......
				.......
				..ABC..
				..+++..
				..DEF..
				.......
				.......
			*/
			name: "multiple adjacent words AAD BBE CCF",
			tilesOnBoard: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 2, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 2, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 2, Column: 4}),
				getTilePlacement(1, 'D', board.Coordinate{Row: 4, Column: 2}),
				getTilePlacement(1, 'E', board.Coordinate{Row: 4, Column: 3}),
				getTilePlacement(1, 'F', board.Coordinate{Row: 4, Column: 4}),
			},
			newTiles: []board.TilePlacement{
				getTilePlacement(1, 'A', board.Coordinate{Row: 3, Column: 2}),
				getTilePlacement(1, 'B', board.Coordinate{Row: 3, Column: 3}),
				getTilePlacement(1, 'C', board.Coordinate{Row: 3, Column: 4}),
			},
			mainWordAxis: board.Horizontal(),
			expectedAdjacent: []board.Word{
				board.Word{
					getWordCell(1, 'A', board.Coordinate{Row: 2, Column: 2}, true),
					getWordCell(1, 'A', board.Coordinate{Row: 3, Column: 2}, false),
					getWordCell(1, 'D', board.Coordinate{Row: 4, Column: 2}, true),
				},
				board.Word{
					getWordCell(1, 'B', board.Coordinate{Row: 2, Column: 3}, true),
					getWordCell(1, 'B', board.Coordinate{Row: 3, Column: 3}, false),
					getWordCell(1, 'E', board.Coordinate{Row: 4, Column: 3}, true),
				},
				board.Word{
					getWordCell(1, 'C', board.Coordinate{Row: 2, Column: 4}, true),
					getWordCell(1, 'C', board.Coordinate{Row: 3, Column: 4}, false),
					getWordCell(1, 'F', board.Coordinate{Row: 4, Column: 4}, true),
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := board.FromString(boardPattern)
			if err != nil {
				t.Fatalf("Failed to create board from pattern: %v", err)
			}
			// Place tiles on the board
			if err := b.SetTile(tt.tilesOnBoard...); err != nil {
				t.Fatalf("Failed to set tiles on board: %v", err)
			}

			extractor := NewExtractor(b)
			adjacentWords := extractor.ExtractAllAdjacentWords(tt.newTiles, tt.mainWordAxis)
			if !reflect.DeepEqual(adjacentWords, tt.expectedAdjacent) {
				visualizer := visualizer.NewConsoleRenderer(
					b,
					tt.newTiles,
					visualizer.VisualizerOptions{
						ShowEffects: false,
						BorderCell:  '█',
						ColorTheme:  visualizer.DefaultColorTheme(),
					})
				renderedBoard, _ := visualizer.Render()
				t.Logf("Board State:\n%s", renderedBoard)
				t.Errorf("Expected adjacent words %v, got %v", tt.expectedAdjacent, adjacentWords)
			}
		})
	}
}
