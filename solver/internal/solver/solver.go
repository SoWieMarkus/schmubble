package solver

import (
	"log/slog"
	"slices"
	"strings"
	"time"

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
	patternExtractor   *PatternExtractor
	wordExtractor      *engine.Extractor
	possibleJokerTiles []board.Tile
}

func NewSolver(b *board.Board, rack game.Rack, language *dictionary.Language) *Solver {
	return &Solver{
		board:              b,
		rack:               rack,
		language:           language,
		patternExtractor:   NewPatternExtractor(b, rack),
		wordExtractor:      engine.NewExtractor(b),
		possibleJokerTiles: language.GetPossibleJokerTiles(),
	}
}

func (s *Solver) Solve() []SolverResult {
	beforePatterns := time.Now()
	patterns := s.patternExtractor.CalculatePatterns()
	durationPatterns := time.Since(beforePatterns)
	slog.Info("calculated patterns", "count", len(patterns), "duration", durationPatterns)

	if len(s.rack) == 0 {
		slog.Info("empty rack, no moves possible")
		return []SolverResult{}
	}

	beforeProcess := time.Now()
	results := []SolverResult{}
	for _, pattern := range patterns {
		patternResults := s.fillPattern(pattern)
		results = append(results, patternResults...)
	}

	slog.Info("found results", "count", len(results))

	found := map[string]bool{}
	uniqueResults := []SolverResult{}
	for _, result := range results {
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
	return results
}

func (s *Solver) fillPattern(pattern Pattern) []SolverResult {
	results := []SolverResult{}
	currentPlacements := []board.TilePlacement{}
	currentRack := s.rack.DeepCopy()
	s.fillPatternRecursive(pattern.Start, "", pattern.Axis, currentRack, currentPlacements, &results, pattern.Length)
	return results
}

func (s *Solver) fillPatternRecursive(current board.Coordinate, currentWord string, axis board.Axis, remainingRack []board.Tile, currentPlacements []board.TilePlacement, results *[]SolverResult, remainingLength int) {
	if remainingLength < 0 {
		slog.Info("error: remaining length negative", "current", current, "word", currentWord, "axis", axis, "rack", remainingRack)
	}
	currentCell := s.board.GetCell(current)
	if currentCell == nil {
		slog.Info("error", "current", current, "word", currentWord, "axis", axis, "rack", remainingRack, "remainingLength", remainingLength)
		panic("illegal state")
	}

	for !currentCell.IsEmpty() && remainingLength > 0 {
		currentWord += string(currentCell.Tile.Letter)
		if !s.language.HasPrefix(currentWord) {
			return
		}
		current = current.Move(axis.Forward)
		currentCell = s.board.GetCell(current)
		remainingLength--
		if currentCell == nil {
			slog.Info("error", "current", current, "word", currentWord, "axis", axis)
			panic("illegal state")
		}
	}

	if remainingLength == 0 {
		if !s.language.HasWord(currentWord) {
			return
		}
		*results = append(*results, SolverResult{
			Placements: currentPlacements,
			Word:       currentWord,
		})
	}

	for idx, tile := range remainingRack {
		tilesToCheck := []board.Tile{tile}
		if tile.IsJoker {
			tilesToCheck = s.possibleJokerTiles
		}
		for _, tileOption := range tilesToCheck {
			nextWord := currentWord + string(tileOption.Letter)
			if !s.language.HasPrefix(nextWord) {
				continue
			}
			placement := board.TilePlacement{
				Coordinate: current,
				Tile:       tileOption,
			}
			adjacentWord := s.wordExtractor.ExtractAdjacentWord(placement, axis.Orthogonal())

			// The adjacent word can be nil if no adjacent word is formed. This is a valid case.
			// But if it is not nil, we need to check if the word exists in the dictionary.
			// If not the placement is invalid.
			if adjacentWord != nil && !s.language.HasWord(adjacentWord.String()) {
				continue
			}
			nextPlacements := make([]board.TilePlacement, len(currentPlacements), len(currentPlacements)+1)
			copy(nextPlacements, currentPlacements)
			nextPlacements = append(nextPlacements, placement)
			// Create a copy of the remaining rack without the used tile
			removedTile := remainingRack[idx]
			remainingRack = slices.Delete(remainingRack, idx, idx+1)
			s.fillPatternRecursive(current.Move(axis.Forward), nextWord, axis, remainingRack, nextPlacements, results, remainingLength-1)
			remainingRack = slices.Insert(remainingRack, idx, removedTile)
		}
	}
}
