package game

import (
	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
)

type Game struct {
	board         *board.Board
	language      *dictionary.Language
	bag           []board.Tile
	currentPlayer int
	turnNumber    int
}
