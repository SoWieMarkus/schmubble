package level

import (
	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/engine"
	"github.com/SoWieMarkus/schmubble/core/tiles"
	"github.com/SoWieMarkus/schmubble/server/internal/domains/level/models"
	levelRepository "github.com/SoWieMarkus/schmubble/server/internal/domains/level/repository"
)

type Service struct {
	levels    levelRepository.Repository
	languages dictionary.LanguageRepository
}

func NewService(
	levels levelRepository.Repository,
	languages dictionary.LanguageRepository,
) *Service {
	return &Service{
		levels:    levels,
		languages: languages,
	}
}

func (s *Service) Solve(userID int64, levelID int64, placements []board.TilePlacement) error {
	level, err := s.levels.GetLevelByID(levelID)
	if err != nil {
		return err
	}
	result, err := s.levels.GetResultByUserIDandLevelID(userID, levelID)
	if err != nil {
		return err
	}

	rack, err := tiles.DecodeRack(level.Rack)
	if err != nil {
		return err
	}

	// Validate that all placement tiles are in the rack
	for _, placement := range placements {
		if _, err := rack.Pop(placement.Tile); err != nil {
			return err
		}
	}

	levelBoard, err := board.FromString(level.Board)
	if err != nil {
		return err
	}

	tilesOnBoard, err := board.DecodeTilePlacements(level.Tiles)
	if err != nil {
		return err
	}

	if err := levelBoard.SetTile(tilesOnBoard...); err != nil {
		return err
	}

	language, err := s.languages.GetLanguage(level.Language)
	if err != nil {
		return err
	}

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
		UserID:   userID,
		LevelID:  levelID,
		Score:    processingResult.Score,
		Solution: board.EncodeTilePlacements(placements),
	}
	if err := s.levels.UpsertResult(updatedResult); err != nil {
		return err
	}
	return nil
}
