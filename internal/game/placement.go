package game

// This file connects the move checks of pkg/rules to the game: the types and
// codes are aliases, so handlers and tests keep using the game package.

import (
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Placement error codes.
const (
	CodeNoTiles        = rules.CodeNoTiles
	CodeTooManyTiles   = rules.CodeTooManyTiles
	CodeUnknownLetter  = rules.CodeUnknownLetter
	CodeTileNotInRack  = rules.CodeTileNotInRack
	CodeOutsideBoard   = rules.CodeOutsideBoard
	CodeCellOccupied   = rules.CodeCellOccupied
	CodeDuplicateCell  = rules.CodeDuplicateCell
	CodeNotInLine      = rules.CodeNotInLine
	CodeNotContiguous  = rules.CodeNotContiguous
	CodeNotConnected   = rules.CodeNotConnected
	CodeWordTooShort   = rules.CodeWordTooShort
	CodeInvalidWord    = rules.CodeInvalidWord
	CodeInvalidJoker   = rules.CodeInvalidJoker
	CodeInvalidPlacing = rules.CodeInvalidPlacing
)

// PlacementInput is one tile a player puts on the board.
type PlacementInput = rules.PlacementInput

// TileInput identifies a tile on the rack.
type TileInput = rules.TileInput

// MoveInput is a move a player makes.
type MoveInput = rules.MoveInput

// Word is a word formed by a move together with its points.
type Word = rules.Word

// evaluate checks a placement of player p completely and scores it.
func (st *state) evaluate(p *player, input []PlacementInput) ([]board.TilePlacement, *board.Result, error) {
	return rules.Evaluate(st.lang, st.boardWithTiles(), p.rack, input)
}

// Evaluate checks a placement of tiles from rack on b, which already holds
// every tile played before, and scores it. It applies the same rules and
// error codes as a move in a game, without a game around it. Rule violations
// are *domain.InvalidMove errors.
func Evaluate(lang *language.Language, b *board.Board, rack tiles.Rack, input []PlacementInput) ([]board.TilePlacement, *board.Result, error) {
	return rules.Evaluate(lang, b, rack, input)
}

// WordsOf lists the words of a result, main word first.
func WordsOf(r *board.Result) []Word {
	return rules.WordsOf(r)
}
