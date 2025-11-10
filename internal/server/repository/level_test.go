package repository

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
	"github.com/SoWieMarkus/schmubble/internal/shared/db"
	"github.com/SoWieMarkus/schmubble/internal/testlib"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

func Test_NewLevelRepository(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()
	levelRepository := NewLevelRepository(&db)
	if levelRepository == nil {
		t.Fatalf("Expected NewLevelRepository to return a non-nil repository")
	}

	if !db.TableExists(models.Level{}) {
		t.Fatalf("Expected Level table to be created")
	}
	if !db.TableExists(models.LevelResult{}) {
		t.Fatalf("Expected LevelResult table to be created")
	}
	if !db.TableExists(models.LevelStatistics{}) {
		t.Fatalf("Expected LevelStatistics table to be created")
	}
}

func TestLevelRepository_GetLevel(t *testing.T) {
	tests := []struct {
		name           string
		existingLevels []any
		number         int
		language       language.Code
		expectedLevel  *models.Level
	}{
		{
			name: "level exists",
			existingLevels: []any{
				&models.Level{Number: 1, Language: language.EN, Board: "board1", Rack: "rack1", ChampionScore: 100},
				&models.Level{Number: 2, Language: language.EN, Board: "board2", Rack: "rack2", ChampionScore: 200},
			},
			number:        1,
			language:      language.EN,
			expectedLevel: &models.Level{Number: 1, Language: language.EN, Board: "board1", Rack: "rack1", ChampionScore: 100},
		},
		{
			name: "level does not exist",
			existingLevels: []any{
				&models.Level{Number: 1, Language: language.EN, Board: "board1", Rack: "rack1", ChampionScore: 100},
				&models.Level{Number: 2, Language: language.EN, Board: "board2", Rack: "rack2", ChampionScore: 200},
			},
			number:        999,
			language:      language.EN,
			expectedLevel: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()
			repo := NewLevelRepository(&db)

			if err := db.Insert(tt.existingLevels...); err != nil {
				t.Fatalf("Failed to insert test levels: %v", err)
			}

			level, err := repo.GetLevel(tt.number, tt.language)
			if err != nil {
				t.Fatalf("GetLevel returned error: %v", err)
			}

			if !reflect.DeepEqual(level, tt.expectedLevel) {
				t.Errorf("Expected level %v, got %v", tt.expectedLevel, level)
			}
		})
	}
}

func TestLevelRepository_GetResult(t *testing.T) {
	tests := []struct {
		name            string
		existingResults []any
		userID          int64
		levelNumber     int
		language        language.Code
		expectedResult  *models.LevelResult
	}{
		{
			name: "result exists",
			existingResults: []any{
				&models.LevelResult{UserID: 1, LevelNumber: 1, Language: language.EN, Score: 150},
				&models.LevelResult{UserID: 1, LevelNumber: 2, Language: language.EN, Score: 200},
			},
			userID:         1,
			levelNumber:    1,
			language:       language.EN,
			expectedResult: &models.LevelResult{UserID: 1, LevelNumber: 1, Language: language.EN, Score: 150},
		},
		{
			name: "result with userID does not exist",
			existingResults: []any{
				&models.LevelResult{UserID: 1, LevelNumber: 1, Language: language.EN, Score: 150},
				&models.LevelResult{UserID: 1, LevelNumber: 2, Language: language.EN, Score: 200},
			},
			userID:         2,
			levelNumber:    1,
			language:       language.EN,
			expectedResult: nil,
		},
		{
			name: "result with language does not exist",
			existingResults: []any{
				&models.LevelResult{UserID: 1, LevelNumber: 1, Language: language.EN, Score: 150},
				&models.LevelResult{UserID: 1, LevelNumber: 2, Language: language.EN, Score: 200},
			},
			userID:         1,
			levelNumber:    1,
			language:       language.DE,
			expectedResult: nil,
		},
		{
			name: "result with level number does not exist",
			existingResults: []any{
				&models.LevelResult{UserID: 1, LevelNumber: 1, Language: language.EN, Score: 150},
				&models.LevelResult{UserID: 1, LevelNumber: 2, Language: language.EN, Score: 200},
			},
			userID:         1,
			levelNumber:    3,
			language:       language.EN,
			expectedResult: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()
			repo := NewLevelRepository(&db)

			if err := db.Insert(tt.existingResults...); err != nil {
				t.Fatalf("Failed to insert test level results: %v", err)
			}

			result, err := repo.GetResult(tt.userID, tt.levelNumber, tt.language)
			if err != nil {
				t.Fatalf("GetResult returned error: %v", err)
			}

			if !reflect.DeepEqual(result, tt.expectedResult) {
				t.Errorf("Expected result %v, got %v", tt.expectedResult, result)
			}
		})
	}
}

func TestLevelRepository_GetAllLevels(t *testing.T) {
	tests := []struct {
		name           string
		existingLevels []any
		language       language.Code
		expectedLevels []models.Level
	}{
		{
			name: "levels exist for language",
			existingLevels: []any{
				&models.Level{Number: 1, Language: language.EN, Board: "board1", Rack: "rack1", ChampionScore: 100},
				&models.Level{Number: 2, Language: language.EN, Board: "board2", Rack: "rack2", ChampionScore: 200},
				&models.Level{Number: 1, Language: language.DE, Board: "board3", Rack: "rack3", ChampionScore: 150},
			},
			language: language.EN,
			expectedLevels: []models.Level{
				{Number: 1, Language: language.EN, Board: "board1", Rack: "rack1", ChampionScore: 100},
				{Number: 2, Language: language.EN, Board: "board2", Rack: "rack2", ChampionScore: 200},
			},
		},
		{
			name: "no levels for language",
			existingLevels: []any{
				&models.Level{Number: 1, Language: language.EN, Board: "board1", Rack: "rack1", ChampionScore: 100},
				&models.Level{Number: 2, Language: language.EN, Board: "board2", Rack: "rack2", ChampionScore: 200},
			},
			language:       language.DE,
			expectedLevels: []models.Level{},
		},
		{
			name: "test ordering of levels for language",
			existingLevels: []any{
				&models.Level{Number: 3, Language: language.EN, Board: "board3", Rack: "rack3", ChampionScore: 200},
				&models.Level{Number: 1, Language: language.EN, Board: "board1", Rack: "rack1", ChampionScore: 100},
				&models.Level{Number: 2, Language: language.EN, Board: "board2", Rack: "rack2", ChampionScore: 200},
			},
			language: language.EN,
			expectedLevels: []models.Level{
				{Number: 1, Language: language.EN, Board: "board1", Rack: "rack1", ChampionScore: 100},
				{Number: 2, Language: language.EN, Board: "board2", Rack: "rack2", ChampionScore: 200},
				{Number: 3, Language: language.EN, Board: "board3", Rack: "rack3", ChampionScore: 200},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()
			repo := NewLevelRepository(&db)

			if err := db.Insert(tt.existingLevels...); err != nil {
				t.Fatalf("Failed to insert test levels: %v", err)
			}

			levels, err := repo.GetAllLevels(tt.language)
			if err != nil {
				t.Fatalf("GetAllLevels returned error: %v", err)
			}

			if !reflect.DeepEqual(levels, tt.expectedLevels) {
				t.Errorf("Expected levels %v, got %v", tt.expectedLevels, levels)
			}
		})
	}
}

func TestLevelRepository_GetAllResultsByUserID(t *testing.T) {
	tests := []struct {
		name            string
		existingResults []any
		userID          int64
		language        language.Code
		expectedResults []models.LevelResult
	}{
		{
			name: "results exist for user and language",
			existingResults: []any{
				&models.LevelResult{UserID: 1, LevelNumber: 1, Language: language.EN, Score: 150},
				&models.LevelResult{UserID: 1, LevelNumber: 2, Language: language.EN, Score: 200},
				&models.LevelResult{UserID: 2, LevelNumber: 1, Language: language.EN, Score: 100},
			},
			userID:   1,
			language: language.EN,
			expectedResults: []models.LevelResult{
				{UserID: 1, LevelNumber: 1, Language: language.EN, Score: 150},
				{UserID: 1, LevelNumber: 2, Language: language.EN, Score: 200},
			},
		},
		{
			name: "no results for user and language",
			existingResults: []any{
				// Wrong user id
				&models.LevelResult{UserID: 1, LevelNumber: 1, Language: language.EN, Score: 150},
				&models.LevelResult{UserID: 1, LevelNumber: 2, Language: language.EN, Score: 200},
				// Wrong language
				&models.LevelResult{UserID: 2, LevelNumber: 1, Language: language.DE, Score: 200},
			},
			userID:          2,
			language:        language.EN,
			expectedResults: []models.LevelResult{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()
			repo := NewLevelRepository(&db)

			if err := db.Insert(tt.existingResults...); err != nil {
				t.Fatalf("Failed to insert test level results: %v", err)
			}

			results, err := repo.GetAllResultsByUserID(tt.userID, tt.language)
			if err != nil {
				t.Fatalf("GetAllResultsByUserID returned error: %v", err)
			}

			if !reflect.DeepEqual(results, tt.expectedResults) {
				t.Errorf("Expected results %v, got %v", tt.expectedResults, results)
			}
		})
	}
}
