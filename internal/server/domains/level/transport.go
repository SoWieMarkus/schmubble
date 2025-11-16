package level

import (
	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

type LevelOverviewDTO struct {
	Number        int           `json:"number"`
	Language      language.Code `json:"language"`
	BronzeScore   int           `json:"bronzeScore"`
	SilverScore   int           `json:"silverScore"`
	GoldScore     int           `json:"goldScore"`
	ChampionScore int           `json:"championScore"`
	BestScore     *int          `json:"bestScore"`
}

// TODO: Test me
func NewLevelOverviewDTO(level models.Level, result *models.LevelResult) LevelOverviewDTO {
	var bestScore *int
	if result != nil {
		bestScore = &result.Score
	}
	return LevelOverviewDTO{
		Number:        level.Number,
		Language:      level.Language,
		BronzeScore:   level.BronzeScore,
		SilverScore:   level.SilverScore,
		GoldScore:     level.GoldScore,
		ChampionScore: level.ChampionScore,
		BestScore:     bestScore,
	}
}

type LevelDTO struct {
	Number        int                   `json:"number"`
	Language      language.Code         `json:"language"`
	Board         string                `json:"board"`
	State         []board.TilePlacement `json:"state"`
	Rack          []tiles.Tile          `json:"rack"`
	BronzeScore   int                   `json:"bronzeScore"`
	SilverScore   int                   `json:"silverScore"`
	GoldScore     int                   `json:"goldScore"`
	ChampionScore int                   `json:"championScore"`
	BestScore     *int                  `json:"bestScore"`
	BestSolution  []board.TilePlacement `json:"bestSolution"`
}

// TODO: Test me
func NewLevelDTO(level models.Level, result *models.LevelResult) LevelDTO {
	state, err := board.DecodeTilePlacements(level.Tiles)
	if err != nil {
		panic("failed to decode level tiles: " + err.Error())
	}

	rack, err := tiles.DecodeTiles(level.Rack)
	if err != nil {
		panic("failed to decode level rack: " + err.Error())
	}

	var bestScore *int
	var solution []board.TilePlacement
	if result != nil {
		bestScore = &result.Score
		solution, err = board.DecodeTilePlacements(result.Solution)
		if err != nil {
			panic("failed to decode level solution: " + err.Error())
		}
	}
	return LevelDTO{
		Number:        level.Number,
		Language:      level.Language,
		Board:         level.Board,
		State:         state,
		Rack:          rack,
		BronzeScore:   level.BronzeScore,
		SilverScore:   level.SilverScore,
		GoldScore:     level.GoldScore,
		ChampionScore: level.ChampionScore,
		BestScore:     bestScore,
		BestSolution:  solution,
	}
}
