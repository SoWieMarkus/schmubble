package solver

import (
	"fmt"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/engine"
	"github.com/SoWieMarkus/schmubble/core/game"
)

func Solve(board *board.Board, rack game.Rack, language *dictionary.Language) []ProcessingResult {
	patternExtractor := NewPatternExtractor(board, rack)
	patterns := patternExtractor.CalculatePatterns()

	slog.Info("found patterns", "patterns", len(patterns))

	wordExtractor := engine.NewExtractor(board)

	permutations := CalculateRackPermutations(rack, language)
	slog.Info("found permutations")

	results := []ProcessingResult{}

	for idx, pattern := range patterns {
		amountOfEmptyCells := len(pattern.EmptyCells)
		permutationsWithLength := (*permutations)[amountOfEmptyCells]
		slog.Info("found permutations", "length", len(permutationsWithLength), "byLenght", amountOfEmptyCells)

		for _, permutation := range permutationsWithLength {
			result, err := solveByPattern(pattern, permutation, *wordExtractor, language)
			if err != nil {
				continue
			}
			results = append(results, *result)
		}
		if idx%20 == 0 {
			slog.Info("progress", "current", idx, "length", len(patterns))
		}
	}

	return results
}

func solveByPattern(pattern Pattern, permutation []board.Tile, wordExtractor engine.Extractor, language *dictionary.Language) (*ProcessingResult, error) {
	placements := pattern.Fill(permutation)

	mainWord, err := wordExtractor.ExtractMainWord(placements, pattern.Axis)

	score := 0
	if err != nil {
		panic(fmt.Sprintf("failed to extract main word: %v", err))
	}
	wordAsString := mainWord.String()
	if !language.HasWord(wordAsString) {
		return nil, fmt.Errorf("main word %s is not valid", wordAsString)
	}
	score += mainWord.Score()

	for _, placement := range placements {
		adjacentWord := wordExtractor.ExtractAdjacentWord(placement, pattern.Axis.Orthogonal())
		// Doesn't have to form an adjacent word
		if adjacentWord == nil {
			continue
		}
		adjacentWordAsString := adjacentWord.String()

		if !language.HasWord(adjacentWordAsString) {
			return nil, fmt.Errorf("adjacent word %s is not valid", adjacentWordAsString)
		}
		score += adjacentWord.Score()
	}

	if len(placements) == game.RackSize {
		score += game.BingoBonus
	}

	return &ProcessingResult{
		Placements: placements,
		Score:      score,
	}, nil
}

func legacySolver(pattern Pattern, rack game.Rack, wordExtractor engine.Extractor) {

}
