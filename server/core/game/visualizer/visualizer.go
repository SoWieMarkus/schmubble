package visualizer

import (
	"fmt"
	"strings"

	"github.com/SoWieMarkus/schmubble/core/game/board"
)

const (
	RESET = "\x1b[0m"
)

type VisualizerOptions struct {
	ShowEffects bool
	ColorTheme  ColorTheme
	BorderCell  rune
}

type BoardRenderer interface {
	Render() string
}

type ConsoleRenderer struct {
	board          *board.Board
	tilePlacements []board.TilePlacement
	options        VisualizerOptions
}

func NewConsoleRenderer(board *board.Board, placements []board.TilePlacement, options VisualizerOptions) *ConsoleRenderer {
	return &ConsoleRenderer{
		board:          board,
		tilePlacements: placements,
		options:        options,
	}
}

type DisplayCell struct {
	DisplayChar     rune
	BackgroundColor string
	LetterColor     string
}

func (r *ConsoleRenderer) buildDisplayMatrix() ([][]DisplayCell, error) {
	display := make([][]DisplayCell, r.board.Height())
	for i := range display {
		display[i] = make([]DisplayCell, r.board.Width())
	}

	for row := 0; row < r.board.Height(); row++ {
		for col := 0; col < r.board.Width(); col++ {
			coordinate := board.Coordinate{Row: row, Column: col}
			cell, err := r.board.GetCell(coordinate)
			if err != nil {
				return nil, err
			}

			// Cell is border
			if cell == nil {
				display[row][col] = DisplayCell{
					DisplayChar:     r.options.BorderCell,
					BackgroundColor: r.options.ColorTheme.BorderBackgroundColor,
					LetterColor:     "",
				}
				continue
			}

			// Cell has tile
			if !cell.IsEmpty() {
				displayCell := DisplayCell{
					DisplayChar:     cell.Tile.Letter,
					LetterColor:     r.options.ColorTheme.ExistingTileLetter,
					BackgroundColor: r.options.ColorTheme.ExistingTileBackground,
				}

				if cell.Tile.IsJoker {
					displayCell.LetterColor = r.options.ColorTheme.JokerTileColor
				}
				display[row][col] = displayCell
				continue
			}

			if !r.options.ShowEffects {
				// Empty cell without effect
				display[row][col] = DisplayCell{
					DisplayChar:     ' ',
					BackgroundColor: "",
					LetterColor:     "",
				}
				continue
			}
			// Empty cell with effect
			display[row][col] = DisplayCell{
				DisplayChar:     r.getEffectCode(cell.Effect),
				BackgroundColor: r.getEffectColor(cell.Effect),
				LetterColor:     "",
			}
		}
	}

	if len(r.tilePlacements) == 0 {
		return display, nil
	}

	for _, placement := range r.tilePlacements {
		cell, err := r.board.GetCell(placement.Coordinate)
		if err != nil {
			return nil, err
		}
		if cell == nil {
			return nil, fmt.Errorf("placement coordinate (%d, %d) is a border cell", placement.Coordinate.Row, placement.Coordinate.Column)
		}
		display[placement.Coordinate.Row][placement.Coordinate.Column] = DisplayCell{
			DisplayChar:     placement.Tile.Letter,
			LetterColor:     r.options.ColorTheme.NewTileLetter,
			BackgroundColor: r.options.ColorTheme.NewTileBackground,
		}
	}
	return display, nil
}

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

func (cr *ConsoleRenderer) renderMoveInfo() string {
	var result strings.Builder
	result.WriteString(fmt.Sprintf("\nMove: %d tiles placed\n", len(cr.tilePlacements)))
	for i, placement := range cr.tilePlacements {
		result.WriteString(fmt.Sprintf("  %d: %c at (%d,%d)\n",
			i+1, placement.Tile.Letter, placement.Coordinate.Row, placement.Coordinate.Column))
	}
	return result.String()
}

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
			result.WriteString(cell.BackgroundColor + cell.LetterColor + string(cell.DisplayChar) + RESET)
		}
		result.WriteString("\n")
	}

	result.WriteString(cr.renderMoveInfo())
	return result.String(), nil
}
