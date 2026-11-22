package solver

import (
	"cmp"
	"slices"
	"strings"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/engine"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

type SolverResult struct {
	Placements []board.TilePlacement `json:"placements"`
	Score      int                   `json:"score"`
	Word       string                `json:"word"`
	Axis       board.Axis            `json:"axis"`
}

func (solverResult *SolverResult) String() string {
	encoded := []string{}
	for _, placement := range solverResult.Placements {
		encoded = append(encoded, placement.Encode())
	}
	return strings.Join(encoded, "|")
}

type Solver struct {
	board         *board.Board
	language      *language.Language
	wordExtractor *engine.Extractor
	// The tile a joker becomes for each letter of the alphabet.
	jokerTiles map[rune]tiles.Tile
	// Whether a letter on a cell forms a valid word across the main word.
	// It depends on the cell, the axis and the letter only, and the same
	// cell is tried by many patterns.
	crossChecks map[crossKey]bool
	results     []SolverResult
}

type crossKey struct {
	coordinate board.Coordinate
	axis       board.Axis
	letter     rune
}

func NewSolver(b *board.Board, lang *language.Language) *Solver {
	jokerTiles := map[rune]tiles.Tile{}
	for _, t := range tiles.GetPossibleJokerTiles(lang) {
		jokerTiles[t.Letter] = t
	}
	return &Solver{
		board:         b,
		language:      lang,
		wordExtractor: engine.NewExtractor(b),
		jokerTiles:    jokerTiles,
		crossChecks:   map[crossKey]bool{},
	}
}

// SortBestFirst orders results by score, best first, and moves of equal
// score by their encoding, so the order does not depend on the order the
// solver found them in.
func SortBestFirst(results []SolverResult) {
	type keyed struct {
		result SolverResult
		key    string
	}
	sorted := make([]keyed, len(results))
	for i, r := range results {
		sorted[i] = keyed{result: r, key: r.String()}
	}
	slices.SortStableFunc(sorted, func(a, b keyed) int {
		return cmp.Or(cmp.Compare(b.result.Score, a.result.Score), cmp.Compare(a.key, b.key))
	})
	for i, k := range sorted {
		results[i] = k.result
	}
}

func (s *Solver) Solve(rack tiles.Rack) []SolverResult {
	if len(rack) == 0 {
		return []SolverResult{}
	}

	patterns := CalculatePatterns(s.board, rack)

	// Get all valid placements for each pattern
	s.results = []SolverResult{}
	used := make([]bool, len(rack))
	for _, pattern := range patterns {
		s.fillPattern(pattern, pattern.Start, 0, nil, s.language.Dictionary.Root(), rack, used, nil)
	}

	// Deduplicate results
	found := map[string]bool{}
	uniqueResults := []SolverResult{}
	for _, result := range s.results {
		key := result.String()
		if !found[key] {
			found[key] = true
			uniqueResults = append(uniqueResults, result)
		}
	}

	// Apply scores
	for i, result := range uniqueResults {
		mainWord, err := s.wordExtractor.ExtractMainWord(result.Placements, result.Axis)
		if err != nil {
			panic(err)
		}
		adjacentWords := s.wordExtractor.ExtractAllAdjacentWords(result.Placements, result.Axis)

		result := board.NewResult(mainWord, adjacentWords)
		uniqueResults[i].Score = result.Score
	}

	return uniqueResults
}

// fillPattern places tiles of rack on the empty cells of pattern, starting
// at coordinate, the cell at index depth of the pattern. word holds the
// letters so far and node is where they lead in the dictionary, so every
// letter is checked by one step down the DAWG. used marks the tiles of rack
// already placed.
func (s *Solver) fillPattern(pattern Pattern, coordinate board.Coordinate, depth int, word []rune, node language.Node, rack tiles.Rack, used []bool, placements []board.TilePlacement) {
	dict := s.language.Dictionary
	if depth == pattern.Length {
		if !dict.Final(node) {
			return
		}
		s.results = append(s.results, SolverResult{
			Placements: placements,
			Word:       string(word),
			Axis:       pattern.Axis,
		})
		return
	}

	next := coordinate.Move(pattern.Axis.Forward)
	cell := s.board.GetCell(coordinate)
	if !cell.IsEmpty() {
		child, ok := dict.Child(node, cell.Tile.Letter)
		if !ok {
			return
		}
		s.fillPattern(pattern, next, depth+1, append(word, cell.Tile.Letter), child, rack, used, placements)
		return
	}

	try := func(tile tiles.Tile, child language.Node, idx int) {
		placement := board.TilePlacement{Coordinate: coordinate, Tile: tile}
		if !s.crossCheck(placement, pattern.Axis) {
			return
		}
		nextPlacements := make([]board.TilePlacement, len(placements), len(placements)+1)
		copy(nextPlacements, placements)
		nextPlacements = append(nextPlacements, placement)
		used[idx] = true
		s.fillPattern(pattern, next, depth+1, append(word, tile.Letter), child, rack, used, nextPlacements)
		used[idx] = false
	}

	for idx, tileInRack := range rack {
		// Equal tiles lead to the same placements, try each kind once.
		if used[idx] || firstUnused(rack, used, tileInRack) != idx {
			continue
		}
		if !tileInRack.IsJoker {
			if child, ok := dict.Child(node, tileInRack.Letter); ok {
				try(tileInRack, child, idx)
			}
			continue
		}
		// A joker can stand for every letter a word continues with.
		for letter, child := range dict.Children(node) {
			if joker, ok := s.jokerTiles[letter]; ok {
				try(joker, child, idx)
			}
		}
	}
}

// crossCheck reports whether placement forms a valid word across axis, the
// axis of the main word. Without a word across it is always valid.
func (s *Solver) crossCheck(placement board.TilePlacement, axis board.Axis) bool {
	key := crossKey{coordinate: placement.Coordinate, axis: axis, letter: placement.Tile.Letter}
	valid, ok := s.crossChecks[key]
	if !ok {
		adjacent := s.wordExtractor.ExtractAdjacentWord(placement, axis)
		valid = adjacent == nil || s.language.HasWord(adjacent.String())
		s.crossChecks[key] = valid
	}
	return valid
}

// firstUnused returns the index of the first tile of rack equal to tile that
// is not used yet.
func firstUnused(rack tiles.Rack, used []bool, tile tiles.Tile) int {
	for i, t := range rack {
		if !used[i] && t == tile {
			return i
		}
	}
	return -1
}
