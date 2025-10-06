package game

import (
	_ "embed"
	"fmt"
	"strings"
)

const (
	MinBoardSize  = 5
	MaxBoardSize  = 30
	EmptyCellCode = '-'
)

// Represents the game board
type Board struct {
	// 2D matrix representing the board
	Cells [][]*Cell
	// Actual height and width of the board
	height int
	width  int
}

// Initialize a new Schmubble board with given width and height
func initialize(width int, height int) (*Board, error) {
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
	return &Board{Cells: cells, height: height, width: width}, nil
}

//go:embed boards/default.board
var defaultBoard string

// Create a default 15x15 Schmubble board with the default special effects
func Default() (*Board, error) {
	return FromString(defaultBoard)
}

// Create a custom Schmubble board from a string representation
func FromString(boardRepresentation string) (*Board, error) {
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
func (board *Board) Width() int {
	return board.width
}

// Get the height of the board
func (board *Board) Height() int {
	return board.height
}

// Get the cell at the specified row and column
func (board *Board) GetCell(coordinate Coordinate) (*Cell, error) {
	if coordinate.Row < 0 || coordinate.Row >= board.Height() || coordinate.Column < 0 || coordinate.Column >= board.Width() {
		return nil, fmt.Errorf("Cell position (%d, %d) is out of bounds for board of size %dx%d", coordinate.Row, coordinate.Column, board.height, board.width)
	}
	return board.Cells[coordinate.Row][coordinate.Column], nil
}

// Set a tile at the specified coordinate, marking the cell as locked.
// Existing locked tiles cannot be overwritten.
// If a tile is set, but the cell is not locked, it will overwrite the existing tile.
func (board *Board) SetTile(coordinate Coordinate, tile Tile) error {
	cell, err := board.GetCell(coordinate)
	if err != nil || cell == nil || cell.IsLocked {
		return fmt.Errorf("Cannot set tile at (%d, %d): %v", coordinate.Row, coordinate.Column, err)
	}
	cell.Tile = &tile
	cell.IsLocked = true
	return nil
}

// Check if there is an adjacent tile in the given direction from the coordinate
func (board *Board) HasAdjacentTileInDirection(coordinate Coordinate, direction Direction) bool {
	adjacentCoordinate := coordinate.Move(direction)
	adjacentCell, err := board.GetCell(adjacentCoordinate)
	// true if there is an adjacent cell (!= nil) and it is not empty
	return err == nil && adjacentCell != nil && !adjacentCell.IsEmpty()
}

// Apply a move to the board, updating the state accordingly
// This does not validate the move, it assumes the move is valid
func (board *Board) ApplyMove(move Move) error {
	for _, subMove := range move.TilesToPlace {
		cell, err := board.GetCell(subMove.Coordinate)
		if err != nil {
			return fmt.Errorf("Error applying move: %v", err)
		}
		if cell == nil {
			return fmt.Errorf("Error applying move: Cell at (%d, %d) does not exist", subMove.Coordinate.Row, subMove.Coordinate.Column)
		}
		if cell.IsLocked {
			return fmt.Errorf("Error applying move: Cell at (%d, %d) is already occupied", subMove.Coordinate.Row, subMove.Coordinate.Column)
		}
		cell.Tile = &subMove.Tile
		cell.IsLocked = true
	}
	return nil
}

func (board *Board) DetermineSinglePlacementAxis(placement Placement) (*Axis, error) {
	axes := []Axis{
		Horizontal(),
		Vertical(),
	}
	for _, axis := range axes {
		if board.HasAdjacentTileInDirection(placement.Coordinate, axis.Forward) || board.HasAdjacentTileInDirection(placement.Coordinate, axis.Backward) {
			return &axis, nil
		}
	}
	return nil, fmt.Errorf("No adjacent tiles found for single placement at (%d, %d)", placement.Coordinate.Row, placement.Coordinate.Column)
}

func (board Board) GetAdjacentWords(move Move) []Word {
	// TODO
	words := []Word{}
	return words
}

func (board Board) GetWord(move Move) Word {
	// TODO
	var word Word
	return word
}

func (board Board) GetAllWords() []Word {
	// TODO
	words := []Word{}
	return words
}
