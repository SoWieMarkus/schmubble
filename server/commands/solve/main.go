package main

import (
	"fmt"
	"strings"

	"github.com/SoWieMarkus/schmubble/core/game"
	"github.com/SoWieMarkus/schmubble/services/solver"
)

const (
	RESET       = "\x1b[0m"
	YELLOW      = "\x1b[33m"
	RED         = "\x1b[31m"
	GREEN       = "\x1b[32m"
	BLUE        = "\x1b[34m"
	CYAN        = "\x1b[36m"
	BG_MAGENTA  = "\x1b[45m"
	BG_RED      = "\x1b[41m"
	BG_GREEN    = "\x1b[42m"
	BG_BLUE     = "\x1b[44m"
	BG_CYAN     = "\x1b[46m"
	EMPTY_CELL  = "."
	BORDER_CELL = "█"
)

// Get the color and character representation for a given effect
func getEffectPrint(effect *game.Effect) (string, rune) {
	startEffect := game.StartEffect()
	doubleLetterEffect := game.DoubleLetterEffect()
	tripleLetterEffect := game.TripleLetterEffect()
	doubleWordEffect := game.DoubleWordEffect()
	tripleWordEffect := game.TripleWordEffect()

	if *effect == startEffect {
		return BG_MAGENTA, game.StartEffectCode
	}
	if *effect == doubleLetterEffect {
		return BG_CYAN, game.DoubleLetterEffectCode
	}
	if *effect == tripleLetterEffect {
		return BG_BLUE, game.TripleLetterEffectCode
	}
	if *effect == doubleWordEffect {
		return BG_RED, game.DoubleWordEffectCode
	}
	if *effect == tripleWordEffect {
		return BG_GREEN, game.TripleWordEffectCode
	}
	return "", '?'
}

// Print the board with optional effects and highlights for the move
// New tiles in the move are highlighted with yellow text on magenta background
// Existing tiles are highlighted with magenta background
func print(board *game.Board, tilesToPlace []game.TilePlacement, showEffects bool) {
	// Create display and highlights matrices
	display := make([][]string, board.Height())
	highlights := make([][]string, board.Height())

	for i := range display {
		display[i] = make([]string, board.Width())
		highlights[i] = make([]string, board.Width())
	}

	// Fill the display with existing board state
	for row := 0; row < board.Height(); row++ {
		for col := 0; col < board.Width(); col++ {
			coord := game.Coordinate{Row: row, Column: col}
			cell, err := board.GetCell(coord)

			if err != nil || cell == nil {
				display[row][col] = BORDER_CELL
				continue
			}

			if !cell.IsEmpty() {
				display[row][col] = string(cell.Tile.Letter)
				// Existing tiles get magenta background
				highlights[row][col] = BG_MAGENTA
				continue
			}
			display[row][col] = EMPTY_CELL
			// Show effect colors for empty cells if requested
			if showEffects && cell.Effect != nil {
				color, code := getEffectPrint(cell.Effect)
				highlights[row][col] = color
				display[row][col] = string(code)
			}
		}
	}

	// Highlight the new move tiles with yellow text and magenta background
	for _, placement := range tilesToPlace {
		row, col := placement.Coordinate.Row, placement.Coordinate.Column
		if row >= 0 && row < board.Height() && col >= 0 && col < board.Width() {
			letter := string(placement.Tile.Letter)
			if placement.Tile.IsJoker {
				letter = "*" // joker representation
			}
			display[row][col] = letter
			highlights[row][col] = BG_MAGENTA + YELLOW
		}
	}

	// Build the result string
	var result strings.Builder

	for row := 0; row < board.Height(); row++ {
		for col := 0; col < board.Width(); col++ {
			highlight := highlights[row][col]
			letter := display[row][col]
			if letter == "" {
				letter = BORDER_CELL
			}
			result.WriteString(highlight + letter + RESET)
		}
		result.WriteString("\n")
	}

	// Add move information
	result.WriteString(fmt.Sprintf("\nMove: %d tiles placed\n", len(tilesToPlace)))
	for i, placement := range tilesToPlace {
		result.WriteString(fmt.Sprintf("  %d: %c at (%d,%d)\n",
			i+1, placement.Tile.Letter, placement.Coordinate.Row, placement.Coordinate.Column))
	}

	fmt.Print(result.String())
}

// Show case how to use the solver package
func main() {
	board, err := game.Default()
	if err != nil {
		panic(err)
	}

	initialState := []game.TilePlacement{
		{Tile: game.Tile{Letter: 'H', Score: 4}, Coordinate: game.Coordinate{Row: 7, Column: 5}},
		{Tile: game.Tile{Letter: 'E', Score: 1}, Coordinate: game.Coordinate{Row: 7, Column: 6}},
		{Tile: game.Tile{Letter: 'L', Score: 1}, Coordinate: game.Coordinate{Row: 7, Column: 7}},
		{Tile: game.Tile{Letter: 'L', Score: 1}, Coordinate: game.Coordinate{Row: 7, Column: 8}},
		{Tile: game.Tile{Letter: 'O', Score: 1}, Coordinate: game.Coordinate{Row: 7, Column: 9}},
	}

	// Place hello on the board
	if err := board.SetTile(initialState...); err != nil {
		panic(err)
	}

	// Define a sample rack
	rack := []game.Tile{
		{Letter: 'A', Score: 1},
		{Letter: 'R', Score: 1},
		{Letter: 'E', Score: 1},
		{Letter: 'T', Score: 1},
		{Letter: 'S', Score: 1},
		{Letter: 'X', Score: 8},
		{Letter: 'Z', Score: 10},
	}

	solver := solver.Solver{
		Board: *board,
	}

	results, err := solver.Solve(rack)
	if err != nil {
		panic(err)
	}

	fmt.Printf("Total moves found: %d\n", len(results))

	for _, result := range results {
		fmt.Printf("Found move with %d placements\n", len(result.Placements))
		print(board, result.Placements, true)
	}
}
