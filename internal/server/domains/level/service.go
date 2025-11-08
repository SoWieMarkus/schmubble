package level

import (
	languageRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/language/repository"
	"github.com/SoWieMarkus/schmubble/internal/server/domains/level/models"
	levelRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/level/repository"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/engine"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

type Service struct {
	levelResults levelRepository.ResultRepository
	levels       levelRepository.AssetRepository

	languages languageRepository.Repository
}

func NewService(
	levelResults levelRepository.ResultRepository,
	levels levelRepository.AssetRepository,
	languages languageRepository.Repository,
) *Service {
	return &Service{
		levels:    levels,
		languages: languages,
	}
}

func (s *Service) Solve(userID int64, levelNumber int, lang language.Code, placements []board.TilePlacement) error {
	language, err := s.languages.GetLanguage(lang)
	if err != nil {
		return err
	}

	level, err := s.levels.GetLevel(levelNumber, lang)
	if err != nil {
		return err
	}
	result, err := s.levelResults.GetResult(userID, levelNumber, lang)
	if err != nil {
		return err
	}

	rack := level.GetRack()

	// Validate that all placement tiles are in the rack
	for _, placement := range placements {
		if _, err := rack.Pop(placement.Tile); err != nil {
			return err
		}
	}

	levelBoard := level.GetBoard()

	processor := engine.NewProcessor(levelBoard, language)
	processingResult, err := processor.Process(placements)
	// TODO: custom error for invalid solution
	if err != nil {
		return err
	}

	// TODO: return error if the solution is not better
	if result != nil && result.Score >= processingResult.Score {
		return nil
	}

	updatedResult := &models.Result{
		UserID:      userID,
		LevelNumber: levelNumber,
		Language:    lang,
		Score:       processingResult.Score,
		Solution:    board.EncodeTilePlacements(placements),
	}
	if err := s.levelResults.UpsertResult(updatedResult); err != nil {
		return err
	}
	return nil
}
