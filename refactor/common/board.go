package common

import (
	_ "embed"
	"fmt"
	"strings"
)

const (
	MinBoardSize  = 5
	MaxBoardSize  = 30
	EmptyCellCode = 'X'
)

type SchmubbleBoard struct {
	// 2D matrix representing the board
	Cells [][]*Cell
	// Actual height and width of the board
	height int
	width  int
}

// Initialize a new Schmubble board with given width and height
func initialize(width int, height int) (*SchmubbleBoard, error) {
	// Check if the dimensions of the board are within the allowed range
	if width < MinBoardSize {
		return nil, fmt.Errorf("The provided width %d is less than the expected minimal board size of %d", width, MinBoardSize)
	}
	if height < MinBoardSize {
		return nil, fmt.Errorf("The provided height %d is less than the expected minimal board size of %d", height, MinBoardSize)
	}
	if width > MaxBoardSize {
		return nil, fmt.Errorf("The provided width %d is greater than the expected maximal board size of %d", width, MaxBoardSize)
	}
	if height > MaxBoardSize {
		return nil, fmt.Errorf("The provided height %d is greater than the expected maximal board size of %d", height, MaxBoardSize)
	}
	// Initialize the 2D slice for the board cells with empty cells
	cells := make([][]*Cell, height)
	for i := range cells {
		cells[i] = make([]*Cell, width)
	}
	return &SchmubbleBoard{Cells: cells, height: height, width: width}, nil
}

//go:embed boards/default.board
var defaultBoard string

// Create a default 15x15 Schmubble board with the default special effects
func Default() (*SchmubbleBoard, error) {
	return FromString(defaultBoard)
}

// Create a custom Schmubble board from a string representation
func FromString(boardRepresentation string) (*SchmubbleBoard, error) {
	rows := strings.Split(boardRepresentation, "\n")
	height := len(rows)
	width := 0
	for _, row := range rows {
		if len(row) > width {
			width = len(row)
		}
	}
	board, err := initialize(width, height)
	if err != nil {
		return nil, err
	}

	for rowIdx, row := range rows {
		for colIdx, char := range row {
			// Empty cells are represented by nil in the matrix
			if char == EmptyCellCode {
				continue
			}
			// Get the effect corresponding to the character
			effect, err := EffectFromCode(char)
			if err != nil {
				return nil, fmt.Errorf("Error parsing effect at row %d, column %d: %c", rowIdx, colIdx, char)
			}
			board.Cells[rowIdx][colIdx] = NewCell(rowIdx, colIdx, effect)
		}
	}
	return board, nil
}

// Get the width of the board
func (board *SchmubbleBoard) Width() int {
	return board.width
}

// Get the height of the board
func (board *SchmubbleBoard) Height() int {
	return board.height
}

// Get the cell at the specified row and column
func (board *SchmubbleBoard) GetCell(row int, column int) (*Cell, error) {
	if row < 0 || row >= board.Height() || column < 0 || column >= board.Width() {
		return nil, fmt.Errorf("Cell position (%d, %d) is out of bounds for board of size %dx%d", row, column, board.height, board.width)
	}
	return board.Cells[row][column], nil
}

// Check if a move is valid for the current state of the board
func (board SchmubbleBoard) Validate(move Move) bool {
	// Check if the move it self is valid
	if !move.Validate() {
		return false
	}
	return false
}

// Calculate the score for a given move
func (board SchmubbleBoard) GetScore(move Move) (int, error) {
	if !board.Validate(move) {
		return 0, fmt.Errorf("Invalid move")
	}

	words := board.GetAdjacentWords(move)
	if len(words) == 0 {
		return 0, fmt.Errorf("No words formed by the move")
	}

	score := 0
	for _, word := range words {
		score += word.GetScore()
	}

	return score, nil
}

// Apply a move to the board, updating the state accordingly
func (board SchmubbleBoard) ApplyMove(move Move) error {
	// First check the move is valid
	if !board.Validate(move) {
		return fmt.Errorf("Invalid move")
	}
	return nil
}

// Get all new words formed by the move
func (board SchmubbleBoard) GetAdjacentWords(move Move) []Word {
	return nil
}

// Create a deep copy of the SchmubbleBoard struct.
func (board SchmubbleBoard) DeepCopy() *SchmubbleBoard {
	return nil
}
