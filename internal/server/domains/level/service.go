package level

import (
	"net/http"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/internal/server/repository"
	"github.com/SoWieMarkus/schmubble/internal/shared/errors"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

type Service struct {
	levels    repository.Level
	languages repository.Language
}

func NewService(
	levels repository.Level,
	languages repository.Language,
) *Service {
	return &Service{
		levels:    levels,
		languages: languages,
	}
}

var ErrLevelNotFound = errors.NewError(http.StatusNotFound, "service.level.not_found", "level not found")

// TODO: Test me
func (s *Service) GetLevel(userID int64, levelNumber int, lang language.Code) (*LevelDTO, error) {
	level, err := s.levels.GetLevel(levelNumber, lang)
	if err != nil {
		return nil, err
	}
	if level == nil {
		return nil, &ErrLevelNotFound
	}

	result, err := s.levels.GetResult(userID, levelNumber, lang)
	if err != nil {
		return nil, err
	}

	dto := NewLevelDTO(*level, result)
	return &dto, nil
}

// TODO: Test me
func (s *Service) GetAllLevelsWithResult(userID int64, lang language.Code) ([]LevelOverviewDTO, error) {
	levels, err := s.levels.GetAllLevels(lang)
	if err != nil {
		return nil, err
	}

	resultsMap := make(map[int]*models.LevelResult)
	results, err := s.levels.GetAllResultsByUserID(userID, lang)
	if err != nil {
		return nil, err
	}
	for _, result := range results {
		resultsMap[result.LevelNumber] = &result
	}

	dtos := make([]LevelOverviewDTO, 0, len(levels))
	for _, level := range levels {
		result, _ := resultsMap[level.Number]
		dto := NewLevelOverviewDTO(level, result)
		dtos = append(dtos, dto)
	}

	return dtos, nil
}

/*func (s *Service) Solve(userID int64, levelNumber int, lang language.Code, placements []board.TilePlacement) error {
	language, err := s.languages.GetLanguage(lang)
	if err != nil {
		return err
	}

	level, err := s.levels.GetLevel(levelNumber, lang)
	if err != nil {
		return err
	}
	result, err := s.levels.GetResult(userID, levelNumber, lang)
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

	updatedResult := &models.LevelResult{
		UserID:      userID,
		LevelNumber: levelNumber,
		Language:    lang,
		Score:       processingResult.Score,
		Solution:    board.EncodeTilePlacements(placements),
	}
	if err := s.levels.UpsertResult(updatedResult); err != nil {
		return err
	}
	return nil
}*/
