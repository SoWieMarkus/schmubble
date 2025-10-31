package solver

import (
	"reflect"
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/game"
	"github.com/SoWieMarkus/schmubble/core/testlib"
	"github.com/SoWieMarkus/schmubble/core/visualizer"
)

func debugPrint(cells []*board.Cell, startIndices []int, endIndices []int) string {
	startPattern := "\n"
	for i := range cells {
		found := slices.Contains(startIndices, i)
		if found {
			startPattern += "v"
			continue
		}
		startPattern += " "
	}
	startPattern += "\n"

	pattern := ""
	for _, cell := range cells {
		if cell == nil {
			pattern += "#"
		} else if cell.IsEmpty() {
			pattern += "."
		} else {
			pattern += "A"
		}
	}

	startPattern += pattern

	endPattern := ""
	for i := range cells {
		found := slices.Contains(endIndices, i)
		if found {
			endPattern += "^"
			continue
		}
		endPattern += " "
	}
	startPattern += "\n" + endPattern
	return startPattern
}

func Test_getCellByIndex(t *testing.T) {
	tests := []struct {
		name     string
		cells    []*board.Cell
		index    int
		expected *board.Cell
	}{
		{
			name:     "index out of bounds (negative)",
			cells:    []*board.Cell{},
			index:    -1,
			expected: nil,
		},
		{
			name:     "index out of bounds (too large)",
			cells:    []*board.Cell{},
			index:    0,
			expected: nil,
		},
		{
			name:     "index out of bounds (way too large)",
			cells:    []*board.Cell{},
			index:    10,
			expected: nil,
		},
		{
			name:     "valid index",
			cells:    []*board.Cell{board.NewCell(0, 0, nil)},
			index:    0,
			expected: board.NewCell(0, 0, nil),
		},
		{
			name:     "valid index nil cell",
			cells:    []*board.Cell{nil, board.NewCell(0, 0, nil)},
			index:    0,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getCellByIndex(tt.cells, tt.index)
			if !reflect.DeepEqual(result, tt.expected) {
				t.Fatalf("Expected cell %v, got %v", tt.expected, result)
			}
		})
	}
}

func Test_isNextCellBorder(t *testing.T) {
	tests := []struct {
		name     string
		cells    []*board.Cell
		index    int
		expected bool
	}{
		{
			name:     "next cell is border (nil)",
			cells:    []*board.Cell{board.NewCell(0, 0, nil), nil},
			index:    0,
			expected: true,
		},
		{
			name:     "next cell is not border",
			cells:    []*board.Cell{board.NewCell(0, 0, nil), board.NewCell(0, 1, nil)},
			index:    0,
			expected: false,
		},
		{
			name:     "next cell is border (next index out of bounds)",
			cells:    []*board.Cell{board.NewCell(0, 0, nil)},
			index:    0,
			expected: true,
		},
		{
			name:     "next cell is border (current index out of bounds +)",
			cells:    []*board.Cell{board.NewCell(0, 0, nil)},
			index:    1,
			expected: true,
		},
		{
			name:     "next cell is border (current index out of bounds -)",
			cells:    []*board.Cell{board.NewCell(0, 0, nil)},
			index:    -1,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isNextCellBorder(tt.cells, tt.index)
			if result != tt.expected {
				t.Fatalf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func Test_isPreviousCellBorder(t *testing.T) {
	tests := []struct {
		name     string
		cells    []*board.Cell
		index    int
		expected bool
	}{
		{
			name:     "previous cell is border (nil)",
			cells:    []*board.Cell{nil, board.NewCell(0, 0, nil)},
			index:    1,
			expected: true,
		},
		{
			name:     "previous cell is not border",
			cells:    []*board.Cell{board.NewCell(0, 0, nil), board.NewCell(0, 1, nil)},
			index:    1,
			expected: false,
		},
		{
			name:     "previous cell is border (previous index out of bounds)",
			cells:    []*board.Cell{board.NewCell(0, 0, nil)},
			index:    0,
			expected: true,
		},
		{
			name:     "previous cell is border (current index out of bounds +)",
			cells:    []*board.Cell{board.NewCell(0, 0, nil)},
			index:    1,
			expected: false,
		},
		{
			name:     "previous cell is border (current index out of bounds -)",
			cells:    []*board.Cell{board.NewCell(0, 0, nil)},
			index:    -1,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isPreviousCellBorder(tt.cells, tt.index)
			if result != tt.expected {
				t.Fatalf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func Test_isPreviousCellEmpty(t *testing.T) {
	a := board.NewTile('A', 1)
	empty := board.NewCell(0, 0, nil)
	tile := board.NewCell(0, 1, nil)
	tile.Tile = &a

	tests := []struct {
		name     string
		cells    []*board.Cell
		index    int
		expected bool
	}{
		{
			name:     "previous cell is empty",
			cells:    []*board.Cell{empty, tile},
			index:    1,
			expected: true,
		},
		{
			name:     "previous cell is filled",
			cells:    []*board.Cell{tile, tile},
			index:    1,
			expected: false,
		},
		{
			name:     "previous cell is border (out of bounds)",
			cells:    []*board.Cell{tile},
			index:    0,
			expected: false,
		},
		{
			name:     "previous cell is border (nil)",
			cells:    []*board.Cell{nil, tile},
			index:    1,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isPreviousCellEmpty(tt.cells, tt.index)
			if result != tt.expected {
				t.Fatalf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func Test_isNextCellEmpty(t *testing.T) {
	a := board.NewTile('A', 1)
	empty := board.NewCell(0, 0, nil)
	tile := board.NewCell(0, 1, nil)
	tile.Tile = &a

	tests := []struct {
		name     string
		cells    []*board.Cell
		index    int
		expected bool
	}{
		{
			name:     "next cell is empty",
			cells:    []*board.Cell{tile, empty},
			index:    0,
			expected: true,
		},
		{
			name:     "next cell is filled",
			cells:    []*board.Cell{tile, tile},
			index:    0,
			expected: false,
		},
		{
			name:     "next cell is border (out of bounds)",
			cells:    []*board.Cell{tile},
			index:    0,
			expected: false,
		},
		{
			name:     "next cell is border (nil)",
			cells:    []*board.Cell{tile, nil},
			index:    0,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isNextCellEmpty(tt.cells, tt.index)
			if result != tt.expected {
				t.Fatalf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func Test_calculateStartIndices(t *testing.T) {
	a := board.NewTile('A', 1)
	empty := board.NewCell(0, 0, nil)
	tile := board.NewCell(0, 1, nil)
	tile.Tile = &a

	tests := []struct {
		name           string
		cells          []*board.Cell
		expectedStarts []int
	}{
		{
			name:           "empty cells",
			cells:          []*board.Cell{},
			expectedStarts: []int{},
		},
		{
			// .
			name:           "only one cell (empty)",
			cells:          []*board.Cell{empty},
			expectedStarts: []int{},
		},
		{
			// A
			name:           "only one cell (filled)",
			cells:          []*board.Cell{tile},
			expectedStarts: []int{},
		},
		{
			// ###
			name:           "all nil cells",
			cells:          []*board.Cell{nil, nil, nil},
			expectedStarts: []int{},
		},
		{
			// Rule 1
			// vv
			// ...
			name: "all cells empty",
			cells: []*board.Cell{
				empty,
				empty,
				empty,
			},
			expectedStarts: []int{0, 1},
		},
		{
			// Rule 2 & 3
			// vv  vv
			// ...#...
			name: "with border cells in between",
			cells: []*board.Cell{
				empty,
				empty,
				empty,
				nil,
				empty,
				empty,
				empty,
			},
			expectedStarts: []int{0, 1, 4, 5},
		},
		{
			// v   vv
			// AAA....
			name: "first cell is start index when filled",
			cells: []*board.Cell{
				tile,
				tile,
				tile,
				empty,
				empty,
				empty,
				empty,
			},
			expectedStarts: []int{0, 4, 5},
		},
		{
			// vv   v
			// .AAA...
			name: "first cell is start index when empty",
			cells: []*board.Cell{
				empty,
				tile,
				tile,
				tile,
				empty,
				empty,
				empty,
			},
			expectedStarts: []int{0, 1, 5},
		},
		{
			// vvv
			// ..AAA..
			name: "first cell is start index when next is empty",
			cells: []*board.Cell{
				empty,
				empty,
				tile,
				tile,
				tile,
				empty,
				empty,
			},
			expectedStarts: []int{0, 1, 2},
		},
		{
			// v   vv
			// A..#...
			name: "start index if previous cell is border and current filled",
			cells: []*board.Cell{
				tile,
				empty,
				empty,
				nil,
				empty,
				empty,
				empty,
			},
			expectedStarts: []int{0, 4, 5},
		},
		{
			//   vv
			// .#.AAA..
			name: "start index if previous cell is border and current empty",
			cells: []*board.Cell{
				empty,
				nil,
				empty,
				tile,
				tile,
				tile,
				empty,
				empty,
			},
			expectedStarts: []int{2, 3},
		},
		{
			// vvvvv   vv
			// ....AAA....
			name: "word in the middle",
			cells: []*board.Cell{
				empty,
				empty,
				empty,
				empty,
				tile,
				tile,
				tile,
				empty,
				empty,
				empty,
				empty,
			},
			expectedStarts: []int{0, 1, 2, 3, 4, 8, 9},
		},
		{
			// vv v v
			// .A.A.A.
			name: "scattered tiles",
			cells: []*board.Cell{
				empty,
				tile,
				empty,
				tile,
				empty,
				tile,
				empty,
			},
			expectedStarts: []int{0, 1, 3, 5},
		},
		{
			//   vv
			// .#...#.
			name: "border cells with empty in between",
			cells: []*board.Cell{
				empty,
				nil,
				empty,
				empty,
				empty,
				nil,
				empty,
			},
			expectedStarts: []int{2, 3},
		},
		{
			// .#.#.#.
			name: "border cells with no valid space in between",
			cells: []*board.Cell{
				empty,
				nil,
				empty,
				nil,
				empty,
				nil,
				empty,
			},
			expectedStarts: []int{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			startIndices := calculateStartIndices(tt.cells)

			if !reflect.DeepEqual(startIndices, tt.expectedStarts) {
				t.Logf("Want:\n%s", debugPrint(tt.cells, tt.expectedStarts, nil))
				t.Logf("Got:\n%s", debugPrint(tt.cells, startIndices, nil))
				t.Fatalf("Expected start indices %v, got %v", tt.expectedStarts, startIndices)
			}
		})
	}
}

func Test_calculateEndIndices(t *testing.T) {
	a := board.NewTile('A', 1)
	empty := board.NewCell(0, 0, nil)
	tile := board.NewCell(0, 1, nil)
	tile.Tile = &a

	tests := []struct {
		name         string
		cells        []*board.Cell
		startIndex   int
		expectedEnds []int
	}{
		{
			name:         "empty cells",
			cells:        []*board.Cell{},
			startIndex:   0,
			expectedEnds: []int{},
		},
		{
			// v
			// ...
			//  ^^
			name: "all cells empty, start at 0",
			cells: []*board.Cell{
				empty,
				empty,
				empty,
			},
			startIndex:   0,
			expectedEnds: []int{1, 2},
		},
		{
			//  v
			// ...
			//   ^
			name: "all cells empty, start at 1",
			cells: []*board.Cell{
				empty,
				empty,
				empty,
			},
			startIndex:   1,
			expectedEnds: []int{2},
		},
		{
			//   v
			// ...
			//
			name: "all cells empty, start at 1",
			cells: []*board.Cell{
				empty,
				empty,
				empty,
			},
			startIndex:   2,
			expectedEnds: []int{},
		},
		{
			//     v
			// ....A#....
			//     ^
			name: "next cell is border (nil), no end indices",
			cells: []*board.Cell{
				empty,
				empty,
				empty,
				empty,
				tile,
				nil,
				empty,
				empty,
				empty,
				empty,
			},
			startIndex:   4,
			expectedEnds: []int{},
		},
		{
			//    v
			// ....A.....
			//     ^^^^^^
			name: "no border cells, multiple end indices",
			cells: []*board.Cell{
				empty,
				empty,
				empty,
				empty,
				tile,
				empty,
				empty,
				empty,
				empty,
				empty,
			},
			startIndex:   3,
			expectedEnds: []int{4, 5, 6, 7, 8, 9},
		},
		{
			// v
			// .........#
			//  ^^^^^^^^
			name: "border at end of array",
			cells: []*board.Cell{
				empty,
				empty,
				empty,
				empty,
				empty,
				empty,
				empty,
				empty,
				empty,
				nil,
			},
			startIndex:   0,
			expectedEnds: []int{1, 2, 3, 4, 5, 6, 7, 8},
		},
		{
			//   v
			// ....A.A...
			//     ^ ^^^^
			name: "split tiles",
			cells: []*board.Cell{
				empty,
				empty,
				empty,
				empty,
				tile,
				empty,
				tile,
				empty,
				empty,
				empty,
			},
			startIndex:   2,
			expectedEnds: []int{4, 6, 7, 8, 9},
		},
		{
			// v
			// .AAAAAAAAA
			//          ^
			name: "empty at start, filled rest",
			cells: []*board.Cell{
				empty,
				tile,
				tile,
				tile,
				tile,
				tile,
				tile,
				tile,
				tile,
				tile,
			},
			startIndex:   0,
			expectedEnds: []int{9},
		},
		{
			//  v
			// AAAAAAAAAA
			//          ^
			name: "start in middle of word (start index invalid, but that is not checked here)",
			cells: []*board.Cell{
				tile,
				tile,
				tile,
				tile,
				tile,
				tile,
				tile,
				tile,
				tile,
				tile,
			},
			startIndex:   1,
			expectedEnds: []int{9},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			endIndices := calculateEndIndices(tt.cells, tt.startIndex)

			if !reflect.DeepEqual(endIndices, tt.expectedEnds) {
				t.Logf("Want:\n%s", debugPrint(tt.cells, []int{tt.startIndex}, tt.expectedEnds))
				t.Logf("Got:\n%s", debugPrint(tt.cells, []int{tt.startIndex}, endIndices))
				t.Fatalf("Expected end indices %v, got %v", tt.expectedEnds, endIndices)
			}
		})
	}
}

func TestPatternExtractor_validate(t *testing.T) {
	boardPattern := "..#..\n.....\n..S..\n.....\n..#.."

	tests := []struct {
		name         string
		pattern      Pattern
		rack         game.Rack
		tilesOnBoard []board.TilePlacement
		expectError  error
	}{
		{
			/*
			 ..#..
			 .....
			 ABCDE <-
			 .....
			 ..#..
			*/
			name: "no empty cells",
			pattern: Pattern{
				Start:  board.Coordinate{Row: 2, Column: 0},
				Axis:   board.Horizontal(),
				Length: 5,
			},
			tilesOnBoard: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 0}, Tile: board.NewTile('A', 1)},
				{Coordinate: board.Coordinate{Row: 2, Column: 1}, Tile: board.NewTile('B', 1)},
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.NewTile('C', 1)},
				{Coordinate: board.Coordinate{Row: 2, Column: 3}, Tile: board.NewTile('D', 1)},
				{Coordinate: board.Coordinate{Row: 2, Column: 4}, Tile: board.NewTile('E', 1)},
			},
			rack:        []board.Tile{{}, {}, {}, {}, {}},
			expectError: errValidatePatternNoEmptyCells,
		},
		{
			/*
			 ..#..
			 .....
			 +++++ <-
			 .....
			 ..#..
			*/
			name: "not enough tiles on rack",
			pattern: Pattern{
				Start:  board.Coordinate{Row: 2, Column: 0},
				Axis:   board.Horizontal(),
				Length: 5,
			},
			rack:         []board.Tile{{}, {}},
			tilesOnBoard: []board.TilePlacement{},
			expectError:  errValidateRackSizeTooSmall,
		},
		{
			/*
			 ..#..
			 +++++
			 ..S..<-
			 .....
			 ..#..
			*/
			name: "no adjacent tiles or start effect",
			pattern: Pattern{
				Start:  board.Coordinate{Row: 1, Column: 0},
				Axis:   board.Horizontal(),
				Length: 5,
			},
			rack:        []board.Tile{{}, {}, {}, {}, {}},
			expectError: errValidatePatternNoAdjacentTiles,
		},
		{
			/*
			 ..#..
			 .....
			 +++++
			 .....
			 ..#..
			*/
			name: "valid pattern with enough tiles that touches start",
			pattern: Pattern{
				Start:  board.Coordinate{Row: 2, Column: 0},
				Axis:   board.Horizontal(),
				Length: 5,
			},
			rack:        []board.Tile{{}, {}, {}, {}, {}},
			expectError: nil,
		},
		{
			/*
			 ..#..
			 +++++
			 ..A..
			 ..B..
			 ..#..
			*/
			name: "valid pattern with enough tiles that touches word",
			pattern: Pattern{
				Start:  board.Coordinate{Row: 1, Column: 0},
				Axis:   board.Horizontal(),
				Length: 5,
			},
			rack: []board.Tile{{}, {}, {}, {}, {}},
			tilesOnBoard: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.NewTile('A', 1)},
				{Coordinate: board.Coordinate{Row: 3, Column: 2}, Tile: board.NewTile('B', 1)},
			},
			expectError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board, err := board.FromString(boardPattern)
			if err != nil {
				t.Fatalf("Failed to create board from string: %v", err)
			}

			if err := board.SetTile(tt.tilesOnBoard...); err != nil {
				t.Fatalf("Failed to place tiles on board: %v", err)
			}

			if err := validate(tt.pattern, board, len(tt.rack)); !testlib.CompareErrors(err, tt.expectError) {
				t.Fatalf("Expected error: %v, got: %v", tt.expectError, err)
			}
		})
	}
}

func Test_calculatePatternsFromCells(t *testing.T) {
	tests := []struct {
		name     string
		cells    []*board.Cell
		axis     board.Axis
		expected []Pattern
	}{
		{
			name:     "no cells",
			cells:    []*board.Cell{},
			axis:     board.Horizontal(),
			expected: []Pattern{},
		},
		{
			name: "one empty cell",
			cells: []*board.Cell{
				board.NewCell(0, 0, nil),
			},
			axis:     board.Horizontal(),
			expected: []Pattern{},
		},
		{
			name: "two empty cells",
			cells: []*board.Cell{
				board.NewCell(0, 0, nil),
				board.NewCell(0, 1, nil),
			},
			axis: board.Horizontal(),
			expected: []Pattern{
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 2,
				},
			},
		},
		{
			name: "three empty cells",
			cells: []*board.Cell{
				board.NewCell(0, 0, nil),
				board.NewCell(0, 1, nil),
				board.NewCell(0, 2, nil),
			},
			axis: board.Horizontal(),
			expected: []Pattern{
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 1},
					Axis:   board.Horizontal(),
					Length: 2,
				},
			},
		},
		{
			name: "four empty cells",
			cells: []*board.Cell{
				board.NewCell(0, 0, nil),
				board.NewCell(0, 1, nil),
				board.NewCell(0, 2, nil),
				board.NewCell(0, 3, nil),
			},
			axis: board.Horizontal(),
			expected: []Pattern{
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 4,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 1},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 1},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 2},
					Axis:   board.Horizontal(),
					Length: 2,
				},
			},
		},
		{
			name: "five empty cells",
			cells: []*board.Cell{
				board.NewCell(0, 0, nil),
				board.NewCell(0, 1, nil),
				board.NewCell(0, 2, nil),
				board.NewCell(0, 3, nil),
				board.NewCell(0, 4, nil),
			},
			axis: board.Horizontal(),
			expected: []Pattern{
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 4,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 5,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 1},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 1},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 1},
					Axis:   board.Horizontal(),
					Length: 4,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 2},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 2},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 3},
					Axis:   board.Horizontal(),
					Length: 2,
				},
			},
		},
		{
			// ..#..#.
			name: "with border cells in between",
			cells: []*board.Cell{
				board.NewCell(0, 0, nil),
				board.NewCell(0, 1, nil),
				nil,
				board.NewCell(0, 3, nil),
				board.NewCell(0, 4, nil),
				nil,
				board.NewCell(0, 6, nil),
			},
			axis: board.Horizontal(),
			expected: []Pattern{
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 3},
					Axis:   board.Horizontal(),
					Length: 2,
				},
			},
		},
		{
			// ..ABCD.
			name: "with filled cells in between",
			cells: []*board.Cell{
				{
					Coordinate: board.Coordinate{Row: 0, Column: 0},
				},
				{
					Coordinate: board.Coordinate{Row: 0, Column: 1},
				},
				{
					Coordinate: board.Coordinate{Row: 0, Column: 2},
					Tile:       &board.Tile{Letter: 'A', Score: 1},
				},
				{
					Coordinate: board.Coordinate{Row: 0, Column: 3},
					Tile:       &board.Tile{Letter: 'B', Score: 1},
				},
				{
					Coordinate: board.Coordinate{Row: 0, Column: 4},
					Tile:       &board.Tile{Letter: 'C', Score: 1},
				},
				{
					Coordinate: board.Coordinate{Row: 0, Column: 5},
					Tile:       &board.Tile{Letter: 'D', Score: 1},
				},
				{
					Coordinate: board.Coordinate{Row: 0, Column: 6},
				},
			},
			axis: board.Horizontal(),
			expected: []Pattern{
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 6,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Horizontal(),
					Length: 7,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 1},
					Axis:   board.Horizontal(),
					Length: 5,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 1},
					Axis:   board.Horizontal(),
					Length: 6,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 2},
					Axis:   board.Horizontal(),
					Length: 4,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 2},
					Axis:   board.Horizontal(),
					Length: 5,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			patterns := calculatePatternsFromCells(tt.cells, tt.axis)
			if !reflect.DeepEqual(patterns, tt.expected) {
				t.Logf("\nGot:  %v\nWant: %v", patterns, tt.expected)
				t.Fatalf("Expected patterns do not match actual patterns")
			}
		})
	}
}

func Test_CalculatePatterns(t *testing.T) {
	tests := []struct {
		name            string
		boardStr        string
		tilesOnBoard    []board.TilePlacement
		rack            game.Rack
		expectedPattern []Pattern
	}{
		{
			/*
			 .....
			 .....
			 ..S..
			 .....
			 .....
			*/
			name:     "empty board",
			boardStr: ".....\n.....\n..S..\n.....\n.....\n",
			rack: game.Rack{
				board.NewTile('A', 1),
				board.NewTile('B', 3),
				board.NewTile('C', 3),
			},
			expectedPattern: []Pattern{
				// Horizontal patterns
				// ..S..
				{
					Start:  board.Coordinate{Row: 2, Column: 0},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 2, Column: 1},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 2, Column: 1},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 2, Column: 2},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 2, Column: 2},
					Axis:   board.Horizontal(),
					Length: 3,
				},

				// Vertical patterns
				// ..S..
				{
					Start:  board.Coordinate{Row: 0, Column: 2},
					Axis:   board.Vertical(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 2},
					Axis:   board.Vertical(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 2},
					Axis:   board.Vertical(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 2, Column: 2},
					Axis:   board.Vertical(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 2, Column: 2},
					Axis:   board.Vertical(),
					Length: 3,
				},
			},
		},
		{
			/*
				...##
				..E..
				ABCD.
				##F..
				##...
			*/
			name:     "complex board",
			boardStr: "...##\n.....\n.....\n##...\n##...",
			rack: game.Rack{
				board.NewTile('A', 1),
				board.NewTile('B', 3),
				board.NewTile('C', 3),
			},
			tilesOnBoard: []board.TilePlacement{
				{Coordinate: board.Coordinate{Row: 1, Column: 2}, Tile: board.NewTile('E', 1)},
				{Coordinate: board.Coordinate{Row: 2, Column: 0}, Tile: board.NewTile('A', 1)},
				{Coordinate: board.Coordinate{Row: 2, Column: 1}, Tile: board.NewTile('B', 3)},
				{Coordinate: board.Coordinate{Row: 2, Column: 2}, Tile: board.NewTile('C', 3)},
				{Coordinate: board.Coordinate{Row: 2, Column: 3}, Tile: board.NewTile('D', 2)},
				{Coordinate: board.Coordinate{Row: 3, Column: 2}, Tile: board.NewTile('F', 4)},
			},
			expectedPattern: []Pattern{
				// Horizontal patterns
				// ...##
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Length: 3,
					Axis:   board.Horizontal(),
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 1},
					Length: 2,
					Axis:   board.Horizontal(),
				},
				// ..E..
				{
					Start:  board.Coordinate{Row: 1, Column: 0},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 0},
					Axis:   board.Horizontal(),
					Length: 4,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 1},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 1},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 1},
					Axis:   board.Horizontal(),
					Length: 4,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 2},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 2},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				// ABCD.
				{
					Start:  board.Coordinate{Row: 2, Column: 0},
					Axis:   board.Horizontal(),
					Length: 5,
				},
				// ##F..
				{
					Start:  board.Coordinate{Row: 3, Column: 2},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 3, Column: 2},
					Axis:   board.Horizontal(),
					Length: 3,
				},
				// ##...
				{
					Start:  board.Coordinate{Row: 4, Column: 2},
					Axis:   board.Horizontal(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 4, Column: 2},
					Axis:   board.Horizontal(),
					Length: 3,
				},

				// Vertical patterns
				// ..A##
				{
					Start:  board.Coordinate{Row: 0, Column: 0},
					Axis:   board.Vertical(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 0},
					Axis:   board.Vertical(),
					Length: 2,
				},
				// ..B##
				{
					Start:  board.Coordinate{Row: 0, Column: 1},
					Axis:   board.Vertical(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 1},
					Axis:   board.Vertical(),
					Length: 2,
				},
				// .ECF.
				{
					Start:  board.Coordinate{Row: 0, Column: 2},
					Axis:   board.Vertical(),
					Length: 4,
				},
				{
					Start:  board.Coordinate{Row: 0, Column: 2},
					Axis:   board.Vertical(),
					Length: 5,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 2},
					Axis:   board.Vertical(),
					Length: 4,
				},
				// #.D..
				{
					Start:  board.Coordinate{Row: 1, Column: 3},
					Axis:   board.Vertical(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 3},
					Axis:   board.Vertical(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 3},
					Axis:   board.Vertical(),
					Length: 4,
				},
				{
					Start:  board.Coordinate{Row: 2, Column: 3},
					Axis:   board.Vertical(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 2, Column: 3},
					Axis:   board.Vertical(),
					Length: 3,
				},
				// #....
				{
					Start:  board.Coordinate{Row: 1, Column: 4},
					Axis:   board.Vertical(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 1, Column: 4},
					Axis:   board.Vertical(),
					Length: 3,
				},
				{
					Start:  board.Coordinate{Row: 2, Column: 4},
					Axis:   board.Vertical(),
					Length: 2,
				},
				{
					Start:  board.Coordinate{Row: 2, Column: 4},
					Axis:   board.Vertical(),
					Length: 3,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			board, err := board.FromString(tt.boardStr)
			if err != nil {
				t.Fatalf("Failed to create board from string: %v", err)
			}

			if err := board.SetTile(tt.tilesOnBoard...); err != nil {
				t.Fatalf("Failed to place tiles on board: %v", err)
			}

			patterns := CalculatePatterns(board, tt.rack)

			if !reflect.DeepEqual(patterns, tt.expectedPattern) {
				t.Logf("\nGot:  %v\nWant: %v", patterns, tt.expectedPattern)
				visualizer := visualizer.NewConsoleRenderer(
					board,
					nil,
					visualizer.VisualizerOptions{
						ShowEffects: true,
						BorderCell:  '█',
						ColorTheme:  visualizer.DefaultColorTheme(),
					})
				renderedBoard, _ := visualizer.Render()
				t.Logf("Board State:\n%s", renderedBoard)

				t.Fatalf("Expected patterns do not match actual patterns")
			}
		})
	}
}
