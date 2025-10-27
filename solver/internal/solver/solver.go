package solver

import (
	"fmt"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
)

type Solver struct {
	Board    board.Board
	Language dictionary.Language
}

type SolveResult struct {
	Placements []board.TilePlacement
	Score      int
}

func NewSolver(board board.Board, languageCode dictionary.LanguageCode) (*Solver, error) {
	language, exists := dictionary.Languages[languageCode]
	if !exists {
		return nil, fmt.Errorf("language with code %s not found", languageCode)
	}

	return &Solver{
		Board:    board,
		Language: language,
	}, nil
}

func IsNextCellBorder(cells []*board.Cell, index int) bool {
	if index < 0 || index >= len(cells)-1 {
		return true
	}
	next := cells[index+1]
	return next == nil
}

func IsPreviousCellBorder(cells []*board.Cell, index int) bool {
	if index <= 0 || index >= len(cells) {
		return false
	}
	previous := cells[index-1]
	return previous == nil
}

// With this method, we determine all possible start indices for NEW words in a given row/column.
// We do not check here, if an occupied cell will be touched by a word that starts at the start index.
// This will be handled later when checking the validity of a proposed word placement.
func CalculateStartIndices(cells []*board.Cell) []int {
	startIndices := make([]int, 0)
	if len(cells) == 0 {
		return startIndices
	}

	/*
		(+) indicated a valid start index
		(x) indicates an invalid start index
		(#) indicates a border (nil) cell
		(A,B,C,...) indicates an occupied cell

		Rules for determining start indices:
		------------------------------------

		FILTERS:

		1a. The last cell of a row/column cannot be a start index, since there is no cell after it.
		This would make a single-letter word which is illegal. This is equivalent to reaching a border cell. (See Rule 1b)
		         v
		.......... ❌
				v
		.......... ✅


		1b. If the next cell is nil (border), the current cell can not be a start index.
		    v
		.....#.... ❌


		2. A border cell (nil) cannot be a start index.
		   v
		...#...... ❌

		DETERMINERS:

		3a. If the first cell is not a border cell (nil), it always is a start index
		v
		ABC....... ✅
		v
		..ABC..... ✅
		v
		.ABC...... ✅


		3b. If the previous cell is nil (border), current is a start index, if the current cell is not nil.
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

	// Rule 1a: End at len(cells) - 1
	for idx := 0; idx < len(cells)-1; idx++ {
		current := cells[idx]
		next := cells[idx+1]

		// Rule 1b & 2
		if next == nil || current == nil {
			continue
		}

		// Rule 3a: If the first cell is not a border cell (nil), it always is a start index
		// Current cell is not nil, due to Rule 3 check before
		if idx == 0 {
			startIndices = append(startIndices, idx)
			continue
		}

		// Rule 3b: If the previous cell is nil (border), the current cell will be a start index, if the current cell is not nil.
		// Current cell is not nil, due to Rule 3 check before
		previous := cells[idx-1]
		if previous == nil {
			startIndices = append(startIndices, idx)
			continue
		}

		// Rule 4: If the previous cell is empty, the current cell is a start index.
		if previous.IsEmpty() {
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
func (s *Solver) CalculateEndIndices(cells []*board.Cell, startIndex int) []int {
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
		Rule 0a: The start index must be inside the bounds of the cells array
		In addition, the start index cannot be the last index, since there must be at least one cell after it to form a word.
		          v Start index
		......... ❌

		v         Start index
		  ....... ❌

		        v Start index
		......... ❌
				^ End index

		       v  Start index
		......... ✅
				^ End index

		Rule 0b: If the start index cell is nil (border) there are no end indices
		     v     Start Index
		....A#.... ❌
		     ^     End Index
	*/

	// Rule 0a
	minPossibleStartIndex := 0
	maxPossibleStartIndex := len(cells) - 2
	if startIndex < minPossibleStartIndex || startIndex > maxPossibleStartIndex {
		return endIndices
	}

	// Rule 0b
	if cells[startIndex] == nil {
		return endIndices
	}

	/*
		Rule 1a: If the next cell is nil (border) the current cell is an end index, if it is not the start index.
		All cells after the end index are not considered for further end indices.

		   v       Start Index
		....A#.... ✅
		    ^      End Index

		    v	   Start Index
		....A#.... ❌
		    ^      End Index

			v	   Start Index
		....A#.... ❌
		      ^    End Index

		   v	   Start Index
		....A#.... ❌
		         ^ End Index


		Rule 1b: If the last cell is not the start index and is not nil (border), it is an end index.
		This is equivalent to reaching a border cell. (See Rule 1a)
		   v	   Start Index
		.........# ❌
		         ^ End Index

		    	 v Start Index
		.........# ❌
		         ^ End Index

		v          Start Index
		.......... ✅
		         ^ End Index


		Rule 2: If the next cell is empty, the current cell is an end index, if it is not the start index
		   v       Start Index
		....A..... ✅
		    ^      End Index

		   v       Start Index
		....A..... ✅
		     ^     End Index

		   v       Start Index
		....A..... ✅
		         ^ End Index

		    v	   Start Index
		....A..... ❌
		    ^      End Index

		  v	       Start Index
		....A..... ❌
		   ^       End Index
	*/

	for endIndex := startIndex; endIndex < len(cells)-1; endIndex++ {
		next := cells[endIndex+1]

		// Rule 1a: If the next cell is nil (border) the current cell is an end index, if it is not the start index
		if next == nil && endIndex != startIndex {
			endIndices = append(endIndices, endIndex)
			return endIndices
		}

		// Rule 2: If the next cell is empty, the current cell is an end index, if it is not the start index
		if next != nil && next.IsEmpty() && endIndex != startIndex {
			endIndices = append(endIndices, endIndex)
			continue
		}
	}

	// Rule 1b: The last cell is not nil, otherwise we would have returned earlier
	lastIndex := len(cells) - 1
	if lastIndex != startIndex {
		endIndices = append(endIndices, lastIndex)
	}

	return endIndices
}

func (s *Solver) Solve(Rack []board.Tile) ([]SolveResult, error) {
	// TODO Implement the solver logic

	// To do find patterns

	// To do fill patterns

	// check validity of patterns

	// calculate scores of patterns

	return []SolveResult{
		{
			Placements: []board.TilePlacement{
				{
					Coordinate: board.Coordinate{Row: 7, Column: 4},
					Tile:       board.Tile{Letter: 'H', Score: 4},
				},
			},
		},
	}, nil
}
