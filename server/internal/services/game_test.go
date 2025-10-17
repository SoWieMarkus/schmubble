package services

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/internal/db/repositories"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func createGameService(db db.Database) *GameService {
	gameRepository := repositories.NewPostgresGameRepository(&db)
	gameParticipantRepository := repositories.NewPostgresGameParticipantRepository(&db)
	playerRepository := repositories.NewPostgresPlayerRepository(&db)
	botRepository := repositories.NewPostgresBotRepository(&db)
	return NewGameService(playerRepository, gameRepository, gameParticipantRepository, botRepository)
}

func TestGameService_validateParticipants(t *testing.T) {
	tests := []struct {
		name         string
		data         []any
		participants []Participant
		wantErr      bool
	}{
		{
			name: "valid participants",
			data: []any{
				&models.Bot{ID: 1, Name: "Bot1"},
				&models.Player{UserID: 2, DisplayName: "Player1", Elo: 1000},
			},
			participants: []Participant{
				{ID: 1, IsBot: true},
				{ID: 2, IsBot: false},
			},
			wantErr: false,
		},
		{
			name: "invalid bot participant",
			data: []any{
				&models.Player{UserID: 1, DisplayName: "Player1", Elo: 1000},
			},
			participants: []Participant{
				{ID: 1, IsBot: true}, // Bot with ID 1 does not exist
				{ID: 2, IsBot: false},
			},
			wantErr: true,
		},
		{
			name: "invalid player participant",
			data: []any{
				&models.Bot{ID: 1, Name: "Bot1"},
			},
			participants: []Participant{
				{ID: 1, IsBot: true},
				{ID: 2, IsBot: false}, // Player with ID 2 does not exist
			},
			wantErr: true,
		},
		{
			name: "duplicate participants",
			data: []any{
				&models.Bot{ID: 1, Name: "Bot1"},
				&models.Player{UserID: 2, DisplayName: "Player1", Elo: 1000},
			},
			participants: []Participant{
				{ID: 1, IsBot: true},
				{ID: 1, IsBot: true}, // Duplicate bot participant
				{ID: 2, IsBot: false},
			},
			wantErr: true,
		},
		{
			name:         "empty participants",
			data:         []any{},
			participants: []Participant{},
			wantErr:      false,
		},
		{
			name: "player and bot with same ID",
			data: []any{
				&models.Bot{ID: 1, Name: "Bot1"},
				&models.Player{UserID: 1, DisplayName: "Player1", Elo: 1000},
			},
			participants: []Participant{
				{ID: 1, IsBot: true},
				{ID: 1, IsBot: false},
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			gameService := createGameService(db)

			if err := db.CreateTable(
				db.AddTable(models.Bot{}),
				db.AddTable(models.Player{}),
			); err != nil {
				t.Fatal(err)
			}

			if err := db.Insert(tt.data...); err != nil {
				t.Fatal(err)
			}

			err := gameService.validateParticipants(tt.participants)
			if (err != nil) != tt.wantErr {
				t.Errorf("validateParticipants() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
