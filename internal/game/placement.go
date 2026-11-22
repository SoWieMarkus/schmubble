package game

// This file turns tiles a player wants to place into pkg placements, checks
// them and maps the errors of the engine to stable codes the website can
// translate.

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/SoWieMarkus/schmubble/internal/domain"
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

// invalidWordPrefix is the message of engine.ErrProcessorInvalidWordFormed,
// which has no sentinel to compare against.
var invalidWordPrefix = strings.TrimSuffix(engine.ErrProcessorInvalidWordFormed("").Error(), " ")

// PlacementInput is one tile a player puts on the board.
type PlacementInput struct {
	Row    int
	Column int
	// The letter shown on the tile. For a joker it is the letter it stands for.
	Letter  string
	IsJoker bool
}

// toPlacements builds pkg placements with the scores of the game language.
func (st *state) toPlacements(input []PlacementInput) ([]board.TilePlacement, error) {
	return toPlacements(st.lang, input)
}

// letter parses a single letter of the game alphabet, case insensitive.
func (st *state) letter(s string) (rune, bool) {
	return parseLetter(st.lang, s)
}

// toPlacements builds pkg placements with the scores of lang.
func toPlacements(lang *language.Language, input []PlacementInput) ([]board.TilePlacement, error) {
	if len(input) == 0 {
		return nil, &domain.InvalidMove{Code: CodeNoTiles}
	}
	if len(input) > schmubble.RackSize {
		return nil, &domain.InvalidMove{Code: CodeTooManyTiles}
	}
	placements := make([]board.TilePlacement, len(input))
	for i, in := range input {
		letter, ok := parseLetter(lang, in.Letter)
		if !ok {
			return nil, &domain.InvalidMove{Code: CodeUnknownLetter}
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

// parseLetter parses a single letter of the alphabet of lang, case insensitive.
func parseLetter(lang *language.Language, s string) (rune, bool) {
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

// checkRack makes sure the rack holds every tile, without changing it.
func checkRack(rack tiles.Rack, ts []tiles.Tile) error {
	remaining := rack.DeepCopy()
	for _, t := range ts {
		if _, err := remaining.Pop(rackTile(t)); err != nil {
			return &domain.InvalidMove{Code: CodeTileNotInRack}
		}
	}
	return nil
}

// checkCells reports placements outside the board, on occupied cells or
// twice on the same cell. The engine finds these too, but only with errors
// that carry no stable identity.
func checkCells(b *board.Board, placements []board.TilePlacement) error {
	seen := map[board.Coordinate]bool{}
	for _, p := range placements {
		cell := b.GetCell(p.Coordinate)
		if cell == nil {
			return &domain.InvalidMove{Code: CodeOutsideBoard}
		}
		if !cell.IsEmpty() {
			return &domain.InvalidMove{Code: CodeCellOccupied}
		}
		if seen[p.Coordinate] {
			return &domain.InvalidMove{Code: CodeDuplicateCell}
		}
		seen[p.Coordinate] = true
	}
	return nil
}

// evaluate checks a placement of player p completely and scores it.
func (st *state) evaluate(p *player, input []PlacementInput) ([]board.TilePlacement, *board.Result, error) {
	placements, err := st.toPlacements(input)
	if err != nil {
		return nil, nil, err
	}
	placed := make([]tiles.Tile, len(placements))
	for i, pl := range placements {
		placed[i] = pl.Tile
	}
	if err := checkRack(p.rack, placed); err != nil {
		return nil, nil, err
	}
	if err := checkCells(st.boardWithTiles(), placements); err != nil {
		return nil, nil, err
	}
	result, err := st.engine().Validate(placements)
	if err != nil {
		return nil, nil, placementError(err)
	}
	return placements, result, nil
}

// Evaluate checks a placement of tiles from rack on b, which already holds
// every tile played before, and scores it. It applies the same rules and
// error codes as a move in a game, without a game around it. Rule violations
// are *domain.InvalidMove errors.
func Evaluate(lang *language.Language, b *board.Board, rack tiles.Rack, input []PlacementInput) ([]board.TilePlacement, *board.Result, error) {
	placements, err := toPlacements(lang, input)
	if err != nil {
		return nil, nil, err
	}
	placed := make([]tiles.Tile, len(placements))
	for i, pl := range placements {
		placed[i] = pl.Tile
	}
	if err := checkRack(rack, placed); err != nil {
		return nil, nil, err
	}
	if err := checkCells(b, placements); err != nil {
		return nil, nil, err
	}
	result, err := engine.NewProcessor(b, lang).Process(placements)
	if err != nil {
		return nil, nil, placementError(err)
	}
	return placements, result, nil
}

// WordsOf lists the words of a result, main word first.
func WordsOf(r *board.Result) []Word {
	return wordsOf(r)
}

// placementError maps errors of pkg/engine and pkg/schmubble to codes.
// Unknown errors pass through unchanged.
func placementError(err error) error {
	switch {
	case errors.Is(err, schmubble.ErrNoTilesToPlace), errors.Is(err, engine.ErrProcessorNoTilesToPlace):
		return &domain.InvalidMove{Code: CodeNoTiles}
	case errors.Is(err, schmubble.ErrTooManyTilesToPlace):
		return &domain.InvalidMove{Code: CodeTooManyTiles}
	case errors.Is(err, schmubble.ErrInvalidJokerTile):
		return &domain.InvalidMove{Code: CodeInvalidJoker}
	case errors.Is(err, schmubble.ErrTileNotInRack):
		return &domain.InvalidMove{Code: CodeTileNotInRack}
	case errors.Is(err, engine.ErrValidatorPlacementsNotAligned):
		return &domain.InvalidMove{Code: CodeNotInLine}
	case errors.Is(err, engine.ErrExtractorPlacementsNotContiguous):
		return &domain.InvalidMove{Code: CodeNotContiguous}
	case errors.Is(err, engine.ErrProcessorInvalidPlacement), errors.Is(err, engine.ErrValidatorNoAdjacentTiles), errors.Is(err, engine.ErrValidatorNoStartCoverage):
		return &domain.InvalidMove{Code: CodeNotConnected}
	case errors.Is(err, engine.ErrValidatorNoAxisDetermined), errors.Is(err, engine.ErrExtractorNoWordFormed):
		return &domain.InvalidMove{Code: CodeWordTooShort}
	case strings.HasPrefix(err.Error(), invalidWordPrefix):
		word := strings.TrimSpace(strings.TrimPrefix(err.Error(), invalidWordPrefix))
		return &domain.InvalidMove{Code: CodeInvalidWord, Word: word}
	}
	var invalid *domain.InvalidMove
	if errors.As(err, &invalid) {
		return err
	}
	return &domain.InvalidMove{Code: CodeInvalidPlacing}
}

// wordsOf lists the words of a result, main word first.
func wordsOf(r *board.Result) []Word {
	words := []Word{{Word: r.MainWord.String(), Score: r.MainWord.Score()}}
	for _, w := range r.AdjacentWords {
		words = append(words, Word{Word: w.String(), Score: w.Score()})
	}
	return words
}
