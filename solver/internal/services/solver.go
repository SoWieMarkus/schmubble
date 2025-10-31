package services

import (
	"errors"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/game"
	"github.com/SoWieMarkus/schmubble/solver/internal/solver"
)

type SolverService struct {
	languages dictionary.LanguageRepository
}

func NewSolverService(languages dictionary.LanguageRepository) *SolverService {
	return &SolverService{
		languages: languages,
	}
}

type SolveRequest struct {
	Board        string                  `json:"board" validate:"required"`
	State        string                  `json:"state" validate:"required"`
	LanguageCode dictionary.LanguageCode `json:"languageCode" validate:"required"`
	Rack         string                  `json:"rack" validate:"required"`
}

var errInvalidBoard = errors.New("invalid board")
var errInvalidLanguage = errors.New("invalid language code")
var errInvalidRack = errors.New("invalid rack")

func (s *SolverService) Solve(request SolveRequest) ([]solver.SolverResult, error) {
	b, err := board.FromString(request.Board)
	if err != nil {
		return nil, errInvalidBoard
	}
	language, err := s.languages.GetLanguage(request.LanguageCode)
	if err != nil {
		return nil, errInvalidLanguage
	}
	rack, err := game.DecodeRack(request.Rack)
	if err != nil {
		return nil, errInvalidRack
	}

	solver := solver.NewSolver(b, rack, language)
	return solver.Solve(), nil
}
