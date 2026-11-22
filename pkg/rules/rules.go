// Package rules turns the moves a player describes (letters on cells, tiles to
// swap) into placements of the engine, checks them and maps every rule
// violation to a stable code that clients can translate.
//
// The server and the mobile core both use it, so a move is judged the same way
// everywhere.
package rules

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/engine"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Placement error codes.
const (
	CodeNoTiles        = "no_tiles"
	CodeTooManyTiles   = "too_many_tiles"
	CodeUnknownLetter  = "unknown_letter"
	CodeTileNotInRack  = "tile_not_in_rack"
	CodeOutsideBoard   = "outside_board"
	CodeCellOccupied   = "cell_occupied"
	CodeDuplicateCell  = "duplicate_cell"
	CodeNotInLine      = "not_in_line"
	CodeNotContiguous  = "not_contiguous"
	CodeNotConnected   = "not_connected"
	CodeWordTooShort   = "word_too_short"
	CodeInvalidWord    = "invalid_word"
	CodeInvalidJoker   = "invalid_joker"
	CodeInvalidPlacing = "invalid_placement"
)

// Errors of an exchange that are not about a single placement.
var (
	ErrNoTilesToExchange   = errors.New("no tiles to exchange")
	ErrTileNotInRack       = errors.New("tile not in rack")
	ErrExchangeNotPossible = errors.New("not enough tiles in the bag to exchange")
)

// InvalidMove is returned when a placement breaks the rules. Code is one of
// the Code constants, Word is set for CodeInvalidWord.
type InvalidMove struct {
	Code string
	Word string
}

func (e *InvalidMove) Error() string {
	if e.Word != "" {
		return "invalid move: " + e.Code + " (" + e.Word + ")"
	}
	return "invalid move: " + e.Code
}

// PlacementInput is one tile a player puts on the board.
type PlacementInput struct {
	Row    int
	Column int
	// The letter shown on the tile. For a joker it is the letter it stands for.
	Letter  string
	IsJoker bool
}

// TileInput identifies a tile on the rack.
type TileInput struct {
	Letter  string
	IsJoker bool
}

// MoveInput is a move a player makes.
type MoveInput struct {
	Type       schmubble.MoveType
	Placements []PlacementInput
	Exchange   []TileInput
}

// Word is a word formed by a move together with its points.
type Word struct {
	Word  string `json:"word"`
	Score int    `json:"score"`
}

// invalidWordPrefix is the message of engine.ErrProcessorInvalidWordFormed,
// which has no sentinel to compare against.
var invalidWordPrefix = strings.TrimSuffix(engine.ErrProcessorInvalidWordFormed("").Error(), " ")

// ToPlacements builds engine placements with the scores of lang.
func ToPlacements(lang *language.Language, input []PlacementInput) ([]board.TilePlacement, error) {
	if len(input) == 0 {
		return nil, &InvalidMove{Code: CodeNoTiles}
	}
	if len(input) > schmubble.RackSize {
		return nil, &InvalidMove{Code: CodeTooManyTiles}
	}
	placements := make([]board.TilePlacement, len(input))
	for i, in := range input {
		letter, ok := ParseLetter(lang, in.Letter)
		if !ok {
			return nil, &InvalidMove{Code: CodeUnknownLetter}
		}
		tile := tiles.NewTile(letter, lang.LetterScores[letter])
		if in.IsJoker {
			tile = tiles.Tile{Letter: letter, Score: 0, IsJoker: true}
		}
		placements[i] = board.TilePlacement{
			Coordinate: board.Coordinate{Row: in.Row, Column: in.Column},
			Tile:       tile,
		}
	}
	return placements, nil
}

// ParseLetter parses a single letter of the alphabet of lang, case insensitive.
func ParseLetter(lang *language.Language, s string) (rune, bool) {
	s = strings.ToUpper(s)
	if utf8.RuneCountInString(s) != 1 {
		return 0, false
	}
	r, _ := utf8.DecodeRuneInString(s)
	for _, a := range lang.Alphabet {
		if a == r {
			return r, true
		}
	}
	return 0, false
}

// rackTile is the tile on the rack a placed tile comes from: a joker is
// placed with a letter but lies on the rack as a plain joker.
func rackTile(t tiles.Tile) tiles.Tile {
	if t.IsJoker {
		return tiles.Joker()
	}
	return t
}

// CheckRack makes sure the rack holds every tile, without changing it.
func CheckRack(rack tiles.Rack, ts []tiles.Tile) error {
	remaining := rack.DeepCopy()
	for _, t := range ts {
		if _, err := remaining.Pop(rackTile(t)); err != nil {
			return &InvalidMove{Code: CodeTileNotInRack}
		}
	}
	return nil
}

// CheckCells reports placements outside the board, on occupied cells or
// twice on the same cell. The engine finds these too, but only with errors
// that carry no stable identity.
func CheckCells(b *board.Board, placements []board.TilePlacement) error {
	seen := map[board.Coordinate]bool{}
	for _, p := range placements {
		cell := b.GetCell(p.Coordinate)
		if cell == nil {
			return &InvalidMove{Code: CodeOutsideBoard}
		}
		if !cell.IsEmpty() {
			return &InvalidMove{Code: CodeCellOccupied}
		}
		if seen[p.Coordinate] {
			return &InvalidMove{Code: CodeDuplicateCell}
		}
		seen[p.Coordinate] = true
	}
	return nil
}

// Evaluate checks a placement of tiles from rack on b, which already holds
// every tile played before, and scores it. Rule violations are *InvalidMove
// errors.
func Evaluate(lang *language.Language, b *board.Board, rack tiles.Rack, input []PlacementInput) ([]board.TilePlacement, *board.Result, error) {
	placements, err := ToPlacements(lang, input)
	if err != nil {
		return nil, nil, err
	}
	placed := make([]tiles.Tile, len(placements))
	for i, pl := range placements {
		placed[i] = pl.Tile
	}
	if err := CheckRack(rack, placed); err != nil {
		return nil, nil, err
	}
	if err := CheckCells(b, placements); err != nil {
		return nil, nil, err
	}
	result, err := engine.NewProcessor(b, lang).Process(placements)
	if err != nil {
		return nil, nil, PlacementError(err)
	}
	return placements, result, nil
}

// ExchangeTiles parses the tiles a player wants to swap and checks that the
// rack holds them and the bag, holding bagCount tiles, is big enough.
func ExchangeTiles(lang *language.Language, rack tiles.Rack, bagCount int, input []TileInput) ([]tiles.Tile, error) {
	if len(input) == 0 {
		return nil, ErrNoTilesToExchange
	}
	exchange := make([]tiles.Tile, len(input))
	for i, in := range input {
		if in.IsJoker {
			exchange[i] = tiles.Joker()
			continue
		}
		letter, ok := ParseLetter(lang, in.Letter)
		if !ok {
			return nil, &InvalidMove{Code: CodeUnknownLetter}
		}
		exchange[i] = tiles.NewTile(letter, lang.LetterScores[letter])
	}
	if err := CheckRack(rack, exchange); err != nil {
		return nil, ErrTileNotInRack
	}
	if len(exchange) >= bagCount {
		return nil, ErrExchangeNotPossible
	}
	return exchange, nil
}

// WordsOf lists the words of a result, main word first.
func WordsOf(r *board.Result) []Word {
	words := []Word{{Word: r.MainWord.String(), Score: r.MainWord.Score()}}
	for _, w := range r.AdjacentWords {
		words = append(words, Word{Word: w.String(), Score: w.Score()})
	}
	return words
}

// PlacementError maps errors of pkg/engine and pkg/schmubble to an
// *InvalidMove. An *InvalidMove passes through unchanged, any other error
// becomes CodeInvalidPlacing.
func PlacementError(err error) error {
	switch {
	case errors.Is(err, schmubble.ErrNoTilesToPlace), errors.Is(err, engine.ErrProcessorNoTilesToPlace):
		return &InvalidMove{Code: CodeNoTiles}
	case errors.Is(err, schmubble.ErrTooManyTilesToPlace):
		return &InvalidMove{Code: CodeTooManyTiles}
	case errors.Is(err, schmubble.ErrInvalidJokerTile):
		return &InvalidMove{Code: CodeInvalidJoker}
	case errors.Is(err, schmubble.ErrTileNotInRack):
		return &InvalidMove{Code: CodeTileNotInRack}
	case errors.Is(err, engine.ErrValidatorPlacementsNotAligned):
		return &InvalidMove{Code: CodeNotInLine}
	case errors.Is(err, engine.ErrExtractorPlacementsNotContiguous):
		return &InvalidMove{Code: CodeNotContiguous}
	case errors.Is(err, engine.ErrProcessorInvalidPlacement), errors.Is(err, engine.ErrValidatorNoAdjacentTiles), errors.Is(err, engine.ErrValidatorNoStartCoverage):
		return &InvalidMove{Code: CodeNotConnected}
	case errors.Is(err, engine.ErrValidatorNoAxisDetermined), errors.Is(err, engine.ErrExtractorNoWordFormed):
		return &InvalidMove{Code: CodeWordTooShort}
	case strings.HasPrefix(err.Error(), invalidWordPrefix):
		word := strings.TrimSpace(strings.TrimPrefix(err.Error(), invalidWordPrefix))
		return &InvalidMove{Code: CodeInvalidWord, Word: word}
	}
	var invalid *InvalidMove
	if errors.As(err, &invalid) {
		return err
	}
	return &InvalidMove{Code: CodeInvalidPlacing}
}
