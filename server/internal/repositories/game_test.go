package repositories

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func TestPostgresGameRepository_NewPostgresGameRepository(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	repo := NewPostgresGameRepository(&db)
	if repo == nil {
		t.Fatal("expected non-nil repository")
	}
	if repo.db != &db {
		t.Fatal("expected repository db to be set correctly")
	}

	if !db.TableExists(models.Game{}) {
		t.Fatal("expected Game table to be created")
	}
	if !db.TableExists(models.GameParticipant{}) {
		t.Fatal("expected GameParticipant table to be created")
	}
	if !db.TableExists(models.GameMove{}) {
		t.Fatal("expected GameMove table to be created")
	}
}

func TestPostgresGameRepository_CreateGame(t *testing.T) {
	tests := []struct {
		name         string
		game         *models.Game
		participants []*models.GameParticipant
		wantErr      bool
	}{
		{
			name: "Create game with participants",
			game: &models.Game{
				ID: 1,
			},
			participants: []*models.GameParticipant{
				{ParticipantID: 1, IsBot: false},
				{ParticipantID: 2, IsBot: true},
			},
			wantErr: false,
		},
		{
			name: "Transaction rollback on participant insert failure",
			game: &models.Game{
				ID: 2,
			},
			participants: []*models.GameParticipant{
				{ParticipantID: 1, IsBot: false},
				// This participant will violate the unique constraint if we insert it twice
				{ParticipantID: 1, IsBot: false},
			},
			wantErr: true,
		},
		{
			name: "Transaction rollback on participant nil value",
			game: &models.Game{
				ID: 2,
			},
			participants: []*models.GameParticipant{
				{ParticipantID: 1, IsBot: false},
				// This participant will violate the unique constraint if we insert it twice
				nil,
			},
			wantErr: true,
		},
		{
			name: "Transaction rollback on participant nil value",
			game: nil,
			participants: []*models.GameParticipant{
				{ParticipantID: 1, IsBot: false},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresGameRepository(&db)

			err := repo.CreateGame(tt.game, tt.participants)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateGame() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				// Validate transaction rollback
				// No games should be created
				var count int
				gameTable := models.Game{}.TableName()
				if err = db.DbMap.SelectOne(&count, "SELECT COUNT(*) FROM "+gameTable); err != nil {
					t.Errorf("failed to count games: %v", err)
					return
				}
				if count != 0 {
					t.Errorf("expected no games to be created, but found %d", count)
				}

				// No participants should be created
				var pCount int
				participantTable := models.GameParticipant{}.TableName()
				if err = db.DbMap.SelectOne(&pCount, "SELECT COUNT(*) FROM "+participantTable); err != nil {
					t.Errorf("failed to count game participants: %v", err)
					return
				}
				if pCount != 0 {
					t.Errorf("expected no game participants to be created, but found %d", pCount)
				}
				return
			}

			// Validate game creation
			var createdGame models.Game
			err = db.SelectOne(&createdGame, "SELECT * FROM "+models.Game{}.TableName()+" WHERE id = $1", tt.game.ID)
			if err != nil {
				t.Errorf("failed to retrieve created game: %v", err)
			}
			// Validate participants creation
			for _, p := range tt.participants {
				var createdParticipant models.GameParticipant
				if err = db.SelectOne(&createdParticipant, "SELECT * FROM "+models.GameParticipant{}.TableName()+" WHERE game_id = $1 AND participant_id = $2 AND is_bot = $3",
					tt.game.ID, p.ParticipantID, p.IsBot); err != nil {
					t.Errorf("failed to retrieve created participant (participant_id=%d, is_bot=%v): %v", p.ParticipantID, p.IsBot, err)
				}
			}
		})
	}
}

func TestPostgresGameRepository_GetNumberOfCreatedGamesByCreatorId(t *testing.T) {
	tests := []struct {
		name          string
		existingGames []any
		userID        int64
		expectedCount int
	}{
		{
			name: "No games for user",
			existingGames: []any{
				&models.Game{ID: 1, CreatorID: 2, Active: true},
				&models.Game{ID: 2, CreatorID: 3, Active: true},
			},
			userID:        1,
			expectedCount: 0,
		},
		{
			name: "Multiple games for user",
			existingGames: []any{
				&models.Game{ID: 1, CreatorID: 1, Active: true},
				&models.Game{ID: 2, CreatorID: 1, Active: true},
				&models.Game{ID: 3, CreatorID: 2, Active: true},
			},
			userID:        1,
			expectedCount: 2,
		},
		{
			name: "Inactive exist games for user",
			existingGames: []any{
				&models.Game{ID: 1, CreatorID: 1, Active: true},
				&models.Game{ID: 2, CreatorID: 1, Active: false},
			},
			userID:        1,
			expectedCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			if err := db.CreateTable(
				db.AddTable(models.Game{}),
			); err != nil {
				t.Fatalf("Failed to create Game table: %v", err)
			}

			if err := db.Insert(tt.existingGames...); err != nil {
				t.Fatalf("Failed to insert existing game: %v", err)
			}

			repo := NewPostgresGameRepository(&db)

			count, err := repo.GetNumberOfCreatedGamesByUserId(tt.userID)
			if err != nil {
				t.Fatalf("GetNumberOfCreatedGamesByUserId() error: %v", err)
			}

			if count != tt.expectedCount {
				t.Errorf("GetNumberOfCreatedGamesByUserId() = %d, want %d", count, tt.expectedCount)
			}
		})
	}
}
