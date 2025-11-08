package board

import (
	_ "embed"
	"fmt"
	"strings"
)

const (
	// The minimum width and height of a Schmubble board
	MinBoardSize = 5
	// The maximum width and height of a Schmubble board
	MaxBoardSize = 30
	// Character representing a border cell in the string representation of the board
	BorderCellCode = '#'
)

// Represents the game board
type Board struct {
	// 2D matrix representing the board
	cells [][]*Cell
	// Actual height and width of the board
	height int
	width  int
}

// Initialize a new Schmubble board with given width and height
func initialize(width int, height int) (*Board, error) {
	// Check if the dimensions of the board are within the allowed range
	if width < MinBoardSize {
		return nil, fmt.Errorf("the provided width %d is less than the expected minimal board size of %d", width, MinBoardSize)
	}
	if height < MinBoardSize {
		return nil, fmt.Errorf("the provided height %d is less than the expected minimal board size of %d", height, MinBoardSize)
	}
	if width > MaxBoardSize {
		return nil, fmt.Errorf("the provided width %d is greater than the expected maximal board size of %d", width, MaxBoardSize)
	}
	if height > MaxBoardSize {
		return nil, fmt.Errorf("the provided height %d is greater than the expected maximal board size of %d", height, MaxBoardSize)
	}
	// Initialize the 2D slice for the board cells with empty cells
	cells := make([][]*Cell, height)
	for i := range cells {
		cells[i] = make([]*Cell, width)
	}
	return &Board{cells: cells, height: height, width: width}, nil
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
			if char == BorderCellCode {
				continue
			}
			// Get the effect corresponding to the character
			effect, err := EffectFromCode(char)
			if err != nil {
				return nil, fmt.Errorf("error parsing effect at row %d, column %d: %c", rowIdx, colIdx, char)
			}
			board.cells[rowIdx][colIdx] = NewCell(rowIdx, colIdx, effect)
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
func (board *Board) GetCell(coordinate Coordinate) *Cell {
	if coordinate.Row < 0 || coordinate.Row >= board.Height() || coordinate.Column < 0 || coordinate.Column >= board.Width() {
		return nil
	}
	return board.cells[coordinate.Row][coordinate.Column]
}

// Set a tile at the specified coordinate.
// Existing tiles cannot be overwritten.
func (board *Board) SetTile(placements ...TilePlacement) error {
	// Early return if invalid input is provided to avoid partial updates
	for _, placement := range placements {
		coordinate := placement.Coordinate
		cell := board.GetCell(coordinate)
		if cell == nil {
			return fmt.Errorf("cannot set tile at (%d, %d): cell is nil", coordinate.Row, coordinate.Column)
		}
		if !cell.IsEmpty() {
			return fmt.Errorf("cannot set tile at (%d, %d): cell is not empty", coordinate.Row, coordinate.Column)
		}
	}

	for _, placement := range placements {
		coordinate := placement.Coordinate
		cell := board.GetCell(coordinate)
		if cell == nil || !cell.IsEmpty() {
			panic("this should never happen due to the earlier validation")
		}
		cell.Tile = &placement.Tile
	}
	return nil
}

// Check if there is an adjacent tile in the given direction from the coordinate
func (board *Board) HasAdjacentTileInDirection(coordinate Coordinate, direction Direction) bool {
	adjacentCoordinate := coordinate.Move(direction)
	adjacentCell := board.GetCell(adjacentCoordinate)
	return adjacentCell != nil && !adjacentCell.IsEmpty()
}

// Check if there is any adjacent tile (up, down, left, right) from the coordinate
func (board *Board) HasAdjacentTile(coordinate Coordinate) bool {
	return board.HasAdjacentTileInDirection(coordinate, Up()) ||
		board.HasAdjacentTileInDirection(coordinate, Down()) ||
		board.HasAdjacentTileInDirection(coordinate, Left()) ||
		board.HasAdjacentTileInDirection(coordinate, Right())
}

// Get all sorted cells in the specified column
func (board *Board) GetColumn(columnIndex int) ([]*Cell, error) {
	if columnIndex < 0 || columnIndex >= board.Width() {
		return nil, fmt.Errorf("invalid column index: %d", columnIndex)
	}
	column := make([]*Cell, board.Height())
	for rowIndex := 0; rowIndex < board.Height(); rowIndex++ {
		cell := board.GetCell(Coordinate{Row: rowIndex, Column: columnIndex})
		column[rowIndex] = cell
	}
	return column, nil
}

// Get all sorted cells in the specified row
func (board *Board) GetRow(rowIndex int) ([]*Cell, error) {
	if rowIndex < 0 || rowIndex >= board.Height() {
		return nil, fmt.Errorf("invalid row index: %d", rowIndex)
	}
	row := make([]*Cell, board.Width())
	for colIndex := 0; colIndex < board.Width(); colIndex++ {
		cell := board.GetCell(Coordinate{Row: rowIndex, Column: colIndex})
		row[colIndex] = cell
	}
	return row, nil
}

func (b *Board) GetState() []TilePlacement {
	placements := []TilePlacement{}
	for rowIdx := 0; rowIdx < b.Height(); rowIdx++ {
		for colIdx := 0; colIdx < b.Width(); colIdx++ {
			cell := b.GetCell(Coordinate{Row: rowIdx, Column: colIdx})
			if cell != nil && !cell.IsEmpty() {
				placement := TilePlacement{
					Coordinate: Coordinate{Row: rowIdx, Column: colIdx},
					Tile:       *cell.Tile,
				}
				placements = append(placements, placement)
			}
		}
	}
	return placements
}

func (b *Board) Encode() string {
	var sb strings.Builder
	for rowIdx := 0; rowIdx < b.Height(); rowIdx++ {
		for colIdx := 0; colIdx < b.Width(); colIdx++ {
			cell := b.GetCell(Coordinate{Row: rowIdx, Column: colIdx})
			if cell == nil {
				sb.WriteRune(BorderCellCode)
				continue
			}
			sb.WriteRune(CodeFromEffect(cell.Effect))
		}
		if rowIdx < b.Height()-1 {
			sb.WriteRune('\n')
		}
	}
	return sb.String()
}
