package solver

import (
	"strings"
	"unicode/utf8"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/engine"
	"github.com/SoWieMarkus/schmubble/core/game"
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
	board              *board.Board
	language           *dictionary.Language
	wordExtractor      *engine.Extractor
	possibleJokerTiles []board.Tile
	results            []SolverResult
}

func NewSolver(b *board.Board, language *dictionary.Language) *Solver {
	return &Solver{
		board:              b,
		language:           language,
		wordExtractor:      engine.NewExtractor(b),
		possibleJokerTiles: language.GetPossibleJokerTiles(),
	}
}

func (s *Solver) Solve(rack game.Rack) []SolverResult {
	if len(rack) == 0 {
		return []SolverResult{}
	}

	patterns := CalculatePatterns(s.board, rack)

	// Get all valid placements for each pattern
	s.results = []SolverResult{}
	for _, pattern := range patterns {
		currentPlacements := []board.TilePlacement{}
		currentRack := rack.DeepCopy()
		s.fillPatternRecursive(pattern, pattern.Start, "", currentRack, currentPlacements)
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

	// TODO: Fix this and maybe find a unified way to score moves (currently its implemented 3 times already)
	for i, result := range uniqueResults {
		mainWord, err := s.wordExtractor.ExtractMainWord(result.Placements, result.Axis)
		if err != nil {
			panic(err)
		}
		adjacentWords := s.wordExtractor.ExtractAllAdjacentWords(result.Placements, result.Axis)

		score := mainWord.Score()
		for _, adjacentWord := range adjacentWords {
			score += adjacentWord.Score()
		}
		if len(result.Placements) == game.BingoBonus {
			score += game.BingoBonus
		}
		uniqueResults[i].Score = score
	}

	return uniqueResults
}

func (s *Solver) fillPatternRecursive(pattern Pattern, coordinate board.Coordinate, word string, rack []board.Tile, placements []board.TilePlacement) {
	if utf8.RuneCountInString(word) == pattern.Length {
		if !s.language.HasWord(word) {
			return
		}
		s.results = append(s.results, SolverResult{
			Placements: placements,
			Word:       word,
			Axis:       pattern.Axis,
		})
		return
	}

	cell := s.board.GetCell(coordinate)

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
			adjacentWord := s.wordExtractor.ExtractAdjacentWord(placement, pattern.Axis)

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
