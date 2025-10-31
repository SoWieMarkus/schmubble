package solver

import (
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/engine"
	"github.com/SoWieMarkus/schmubble/core/game"
)

type SolverResult struct {
	Placements []board.TilePlacement
	Score      int
	Word       string
}

func (solverResult *SolverResult) String() string {
	encoded := []string{}
	for _, placement := range solverResult.Placements {
		encoded = append(encoded, placement.Encode())
	}
	return strings.Join(encoded, "|")
}

type Solver struct {
	board              *board.Board
	rack               game.Rack
	language           *dictionary.Language
	wordExtractor      *engine.Extractor
	possibleJokerTiles []board.Tile
	results            []SolverResult
}

func NewSolver(b *board.Board, rack game.Rack, language *dictionary.Language) *Solver {
	return &Solver{
		board:              b,
		rack:               rack,
		language:           language,
		wordExtractor:      engine.NewExtractor(b),
		possibleJokerTiles: language.GetPossibleJokerTiles(),
	}
}

func (s *Solver) Solve() []SolverResult {
	beforePatterns := time.Now()
	patterns := CalculatePatterns(s.board, s.rack)
	durationPatterns := time.Since(beforePatterns)
	slog.Info("calculated patterns", "count", len(patterns), "duration", durationPatterns)

	if len(s.rack) == 0 {
		slog.Info("empty rack, no moves possible")
		return []SolverResult{}
	}

	s.results = []SolverResult{}
	beforeProcess := time.Now()
	results := []SolverResult{}
	for _, pattern := range patterns {
		currentPlacements := []board.TilePlacement{}
		currentRack := s.rack.DeepCopy()
		s.fillPatternRecursive(pattern, pattern.Start, "", currentRack, currentPlacements)
	}

	slog.Info("found results", "count", len(s.results))

	found := map[string]bool{}
	uniqueResults := []SolverResult{}
	for _, result := range s.results {
		key := result.String()
		if !found[key] {
			found[key] = true
			uniqueResults = append(uniqueResults, result)
		}
	}
	results = uniqueResults
	slog.Info("unique results", "count", len(results))
	durationProcess := time.Since(beforeProcess)
	slog.Info("processed patterns", "duration", durationProcess)
	return s.results
}

func (s *Solver) fillPatternRecursive(pattern Pattern, coordinate board.Coordinate, word string, rack []board.Tile, placements []board.TilePlacement) {
	if utf8.RuneCountInString(word) == pattern.Length {
		if !s.language.HasWord(word) {
			return
		}
		s.results = append(s.results, SolverResult{
			Placements: placements,
			Word:       word,
		})
		return
	}

	cell := s.board.GetCell(coordinate)

	if cell == nil {
		slog.Info("failed", "pattern", pattern, "coordinate", coordinate, "word", word, "rack", rack, "placements", placements)
		panic("invalid state")
	}

	if !cell.IsEmpty() {
		word += string(cell.Tile.Letter)
		nextCoordinate := coordinate.Move(pattern.Axis.Forward)
		s.fillPatternRecursive(pattern, nextCoordinate, word, rack, placements)
		return
	}

	for idx, tileInRack := range rack {
		tilesToCheck := []board.Tile{tileInRack}
		// If the tile is a joker, all letters of the language need to be checked
		if tileInRack.IsJoker {
			tilesToCheck = s.possibleJokerTiles
		}

		for _, tile := range tilesToCheck {
			nextWord := word + string(tile.Letter)
			if !s.language.HasPrefix(nextWord) {
				continue
			}
			placement := board.TilePlacement{
				Coordinate: coordinate,
				Tile:       tile,
			}
			orthogonalAxis := pattern.Axis.Orthogonal()
			adjacentWord := s.wordExtractor.ExtractAdjacentWord(placement, orthogonalAxis)

			// The adjacent word can be nil if no adjacent word is formed. This is a valid case.
			// But if it is not nil, we need to check if the word exists in the dictionary.
			// If not the placement is invalid.
			if adjacentWord != nil && !s.language.HasWord(adjacentWord.String()) {
				continue
			}

			nextPlacements := make([]board.TilePlacement, len(placements), len(placements)+1)
			copy(nextPlacements, placements)
			nextPlacements = append(nextPlacements, placement)

			// Create a copy of the remaining rack without the used tile
			removedTile := rack[idx]
			rack = append(rack[:idx], rack[idx+1:]...)

			nextCoordinate := coordinate.Move(pattern.Axis.Forward)
			s.fillPatternRecursive(pattern, nextCoordinate, nextWord, rack, nextPlacements)

			// Restore the rack
			rack = append(rack[:idx], append([]board.Tile{removedTile}, rack[idx:]...)...)
		}
	}
}
