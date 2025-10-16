package visualizer

import (
	"fmt"
	"strings"

	"github.com/SoWieMarkus/schmubble/core/board"
)

const (
	RESET = "\x1b[0m"
)

type VisualizerOptions struct {
	// Whether to show cell effects (like double letter score) on the board, if the cell is empty
	ShowEffects bool
	// Color theme to use for rendering
	ColorTheme ColorTheme
	// Character to use for border cells
	BorderCell rune
}

type BoardRenderer interface {
	Render() string
}

type ConsoleRenderer struct {
	board          *board.Board
	tilePlacements []board.TilePlacement
	options        VisualizerOptions
}

// Create a new console renderer with the given board, placements, and options
func NewConsoleRenderer(board *board.Board, placements []board.TilePlacement, options VisualizerOptions) *ConsoleRenderer {
	return &ConsoleRenderer{
		board:          board,
		tilePlacements: placements,
		options:        options,
	}
}

// Internal struct to represent how a cell should be displayed
type displayCell struct {
	displayChar     rune
	backgroundColor string
	letterColor     string
}

// Build the matrix that represents how each cell of the board should be displayed
func (r *ConsoleRenderer) buildDisplayMatrix() ([][]displayCell, error) {
	display := make([][]displayCell, r.board.Height())
	for i := range display {
		display[i] = make([]displayCell, r.board.Width())
	}

	for row := 0; row < r.board.Height(); row++ {
		for col := 0; col < r.board.Width(); col++ {
			coordinate := board.Coordinate{Row: row, Column: col}
			cell := r.board.GetCell(coordinate)

			// Cell is border
			if cell == nil {
				display[row][col] = displayCell{
					displayChar:     r.options.BorderCell,
					backgroundColor: r.options.ColorTheme.BorderBackgroundColor,
					letterColor:     "",
				}
				continue
			}

			// Cell has tile
			if !cell.IsEmpty() {
				displayCell := displayCell{
					displayChar:     cell.Tile.Letter,
					letterColor:     r.options.ColorTheme.ExistingTileLetter,
					backgroundColor: r.options.ColorTheme.ExistingTileBackground,
				}

				if cell.Tile.IsJoker {
					displayCell.letterColor = r.options.ColorTheme.JokerTileColor
				}
				display[row][col] = displayCell
				continue
			}

			if !r.options.ShowEffects {
				// Empty cell without effect
				display[row][col] = displayCell{
					displayChar:     ' ',
					backgroundColor: "",
					letterColor:     "",
				}
				continue
			}
			// Empty cell with effect
			display[row][col] = displayCell{
				displayChar:     r.getEffectCode(cell.Effect),
				backgroundColor: r.getEffectColor(cell.Effect),
				letterColor:     "",
			}
		}
	}

	if len(r.tilePlacements) == 0 {
		return display, nil
	}

	for _, placement := range r.tilePlacements {
		cell := r.board.GetCell(placement.Coordinate)
		if cell == nil {
			return nil, fmt.Errorf("placement coordinate (%d, %d) is a border cell", placement.Coordinate.Row, placement.Coordinate.Column)
		}
		display[placement.Coordinate.Row][placement.Coordinate.Column] = displayCell{
			displayChar:     placement.Tile.Letter,
			letterColor:     r.options.ColorTheme.NewTileLetter,
			backgroundColor: r.options.ColorTheme.NewTileBackground,
		}
	}
	return display, nil
}

// Helper to map effect to color code
func (r *ConsoleRenderer) getEffectColor(effect *board.Effect) string {
	if effect == nil {
		return ""
	}

	theme := r.options.ColorTheme

	switch effect.Type {
	case board.EffectTypeStart:
		return theme.StartEffect
	case board.EffectTypeDoubleLetter:
		return theme.DoubleLetterEffect
	case board.EffectTypeTripleLetter:
		return theme.TripleLetterEffect
	case board.EffectTypeDoubleWord:
		return theme.DoubleWordEffect
	case board.EffectTypeTripleWord:
		return theme.TripleWordEffect
	default:
		return theme.UnknownEffect
	}
}

// Helper to map effect to display character
func (r *ConsoleRenderer) getEffectCode(effect *board.Effect) rune {
	if effect == nil {
		return board.EffectCodeEmpty
	}

	switch effect.Type {
	case board.EffectTypeDoubleLetter:
		return board.EffectCodeDoubleLetter
	case board.EffectTypeTripleLetter:
		return board.EffectCodeTripleLetter
	case board.EffectTypeDoubleWord:
		return board.EffectCodeDoubleWord
	case board.EffectTypeTripleWord:
		return board.EffectCodeTripleWord
	case board.EffectTypeStart:
		return board.EffectCodeStart
	default:
		return '?'
	}
}

// Render information about the move (tile placements)
func (cr *ConsoleRenderer) renderMoveInfo() string {
	var result strings.Builder
	result.WriteString(fmt.Sprintf("\nMove: %d tiles placed\n", len(cr.tilePlacements)))
	for i, placement := range cr.tilePlacements {
		result.WriteString(fmt.Sprintf("  %d: %c at (%d,%d)\n",
			i+1, placement.Tile.Letter, placement.Coordinate.Row, placement.Coordinate.Column))
	}
	return result.String()
}

// Render the board and placements to a string suitable for console output
func (cr *ConsoleRenderer) Render() (string, error) {
	displayMatrix, err := cr.buildDisplayMatrix()
	if err != nil {
		return "", err
	}
	if displayMatrix == nil {
		return "", fmt.Errorf("display matrix is nil")
	}
	var result strings.Builder

	// Board rendern
	for row := 0; row < cr.board.Height(); row++ {
		for col := 0; col < cr.board.Width(); col++ {
			cell := &displayMatrix[row][col]
			result.WriteString(cell.backgroundColor + cell.letterColor + string(cell.displayChar) + RESET)
		}
		result.WriteString("\n")
	}

	result.WriteString(cr.renderMoveInfo())
	return result.String(), nil
}
