package solver

import (
	"reflect"
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/board"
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

func Test_CalculateStartIndices(t *testing.T) {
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
			startIndices := CalculateStartIndices(tt.cells)

			if !reflect.DeepEqual(startIndices, tt.expectedStarts) {
				t.Logf("Want:\n%s", debugPrint(tt.cells, tt.expectedStarts, nil))
				t.Logf("Got:\n%s", debugPrint(tt.cells, startIndices, nil))
				t.Fatalf("Expected start indices %v, got %v", tt.expectedStarts, startIndices)
			}
		})
	}
}
