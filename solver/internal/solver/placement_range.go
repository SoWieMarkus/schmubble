package solver

import "github.com/SoWieMarkus/schmubble/core/board"

type PlacementRange struct {
	Start  board.Coordinate
	Axis   board.Axis
	Length int
}

// Get the cell at the given index in the cells slice.
// Returns nil if the index is out of bounds.
func getCellByIndex(cells []*board.Cell, index int) *board.Cell {
	if index < 0 || index >= len(cells) {
		return nil
	}
	return cells[index]
}

// Check if the next cell is a border (nil cell or out of bounds).
func isNextCellBorder(cells []*board.Cell, index int) bool {
	return getCellByIndex(cells, index+1) == nil

}

// Check if the previous cell is a border (nil cell or out of bounds).
func isPreviousCellBorder(cells []*board.Cell, index int) bool {
	return getCellByIndex(cells, index-1) == nil
}

func isPreviousCellEmpty(cells []*board.Cell, index int) bool {
	previousIdx := index - 1
	cell := getCellByIndex(cells, previousIdx)
	if cell == nil {
		return false
	}
	return cell.IsEmpty()
}

func isNextCellEmpty(cells []*board.Cell, index int) bool {
	nextIdx := index + 1
	cell := getCellByIndex(cells, nextIdx)
	if cell == nil {
		return false
	}
	return cell.IsEmpty()
}

// With this method, we determine all possible start indices for NEW words in a given row/column.
// We do not check here, if an occupied cell will be touched by a word that starts at the start index.
// This will be handled later when checking the validity of a proposed word placement.
func calculateStartIndices(cells []*board.Cell) []int {
	startIndices := make([]int, 0)
	if len(cells) == 0 {
		return startIndices
	}

	/*
		(+) indicated a valid start index
		(x) indicates an invalid start index
		(#) indicates a border (nil) cell
		(A,B,C,...) indicates an occupied cell

		Definitions:

		Rules for determining start indices:
		------------------------------------:

		1. A border cell (nil) cannot be a start index.
		   v
		...#...... ❌

		2. If the next cell is a border (end of array + 1 or nil), the current cell can not be a start index.
		This would make a single-letter word which is illegal.
		         v
		.......... ❌
		    v
		.....#.... ❌
				v
		.......... ✅
			v
		......#... ✅

		3. If the previous cell is a border (start of array -1 or nil cell), the current cell is a start index.
		v
		ABC....... ✅
		v
		..ABC..... ✅
		v
		.ABC...... ✅
		   v
		..#ABC.... ✅
		   v
		..#.ABC... ✅

		4. If the previous cell is empty, the current cell is a start index.
		If it is not empty, this will extend existing words, not start new ones.
		This indirectly handles the start of an existing word as well.
		      v
		...ABC.... ❌
			v
		...ABC.... ❌
		  v
		.A.ABC.... ❌
		  v
		...ABC.... ✅
		   v
		...ABC.... ✅
		       v
		...ABC.... ✅
	*/

	for idx := range cells {
		current := cells[idx]

		// Rule 1
		if current == nil {
			continue
		}

		// Rule 2
		if isNextCellBorder(cells, idx) {
			continue
		}

		// Rule 3
		if isPreviousCellBorder(cells, idx) {
			startIndices = append(startIndices, idx)
			continue
		}

		// Rule 4
		if isPreviousCellEmpty(cells, idx) {
			startIndices = append(startIndices, idx)
		}

	}
	return startIndices
}

// Given a list of cells and a start index, calculate all possible end indices for words starting at the start index.
// An end index is valid if all cells from start index to end index are occupied or empty (not nil).
// This will not consider if the word can be formed with the amount of tiles in the rack.
// This will also not check if the cells are touched by other words on the board.
// This will be handled later when checking the validity of a proposed word placement.
func calculateEndIndices(cells []*board.Cell, startIndex int) []int {
	endIndices := make([]int, 0)
	if len(cells) == 0 {
		return endIndices
	}

	/*
		(+) indicated a valid end index
		(x) indicates an invalid end index
		(#) indicates a border (nil) cell
		(A,B,C,...) indicates an occupied cell

		Rules for determining end indices:
		----------------------------------

		Rule 0: The start index must be inside the bounds of the cells array

		Rule 1: The end index must be greater than the start index
			v	   Start Index
		....A#.... ❌
		    ^      End Index

			v	   Start Index
		....A..... ❌
		    ^      End Index

		Rule 2: If the current cell is a border (nil), stop processing further end indices.
			v	   Start Index
		....A#.... ❌
		       ^   End Index


		Rule 3: If the next cell is a border (end of the array + 1 or nil) the current cell is an end index.
		All cells after the end index are not considered for further end indices.
			v	   Start Index
		....A#.... ❌
		      ^    End Index

		   v	   Start Index
		....A#.... ❌
		         ^ End Index

			v	   Start Index
		.........# ❌
		         ^ End Index

			v	   Start Index
		.........# ✅
		        ^  End Index

		v          Start Index
		.......... ✅
		         ^ End Index

		   v       Start Index
		....A#.... ✅
		    ^      End Index

		Rule 4: If the next cell is empty, the current cell is an end index, if it is not the start index
		   v       Start Index
		....A..... ✅
		    ^      End Index

		   v       Start Index
		....A..... ✅
		     ^     End Index

		   v       Start Index
		....A..... ✅
		         ^ End Index

		  v	       Start Index
		....A..... ❌
		   ^       End Index

		  v	       Start Index
		....A.A... ❌
		     ^     End Index
	*/

	// Rule 0
	if startIndex < 0 || startIndex > len(cells)-1 {
		return endIndices
	}

	// Rule 1: Start iterating from startIndex + 1, so end index is always > start index
	for endIndex := startIndex + 1; endIndex < len(cells); endIndex++ {
		// Rule 2
		if cells[endIndex] == nil {
			break
		}

		// Rule 3
		if isNextCellBorder(cells, endIndex) {
			endIndices = append(endIndices, endIndex)
			break
		}

		// Rule 4
		if isNextCellEmpty(cells, endIndex) {
			endIndices = append(endIndices, endIndex)
		}
	}

	return endIndices
}

func CalculatePlacementRanges(b board.Board) []PlacementRange {
	placementRanges := make([]PlacementRange, 0)

	// Calculate horizontal placement ranges
	for rowIdx := 0; rowIdx < b.Height(); rowIdx++ {
		cells, err := b.GetRow(rowIdx)
		if err != nil {
			panic(err)
		}
		startIndices := calculateStartIndices(cells)

		for _, startIdx := range startIndices {
			endIndices := calculateEndIndices(cells, startIdx)
			for _, endIdx := range endIndices {
				length := endIdx - startIdx + 1
				placementRanges = append(placementRanges, PlacementRange{
					Start:  board.Coordinate{Row: rowIdx, Column: startIdx},
					Axis:   board.Horizontal(),
					Length: length,
				})
			}
		}
	}

	// Calculate vertical placement ranges
	for colIdx := 0; colIdx < b.Width(); colIdx++ {
		cells, err := b.GetColumn(colIdx)
		if err != nil {
			panic(err)
		}
		startIndices := calculateStartIndices(cells)

		for _, startIdx := range startIndices {
			endIndices := calculateEndIndices(cells, startIdx)
			for _, endIdx := range endIndices {
				length := endIdx - startIdx + 1
				placementRanges = append(placementRanges, PlacementRange{
					Start:  board.Coordinate{Row: startIdx, Column: colIdx},
					Axis:   board.Vertical(),
					Length: length,
				})
			}
		}
	}

	return placementRanges
}
