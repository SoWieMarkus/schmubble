package repositories

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
)

func PostgresSchmubbleRepository_NewPostgresSchmubbleRepository(t *testing.T) {
	dbEnv := testlib.SQLite(t)
	db := db.Database{DbMap: dbEnv.DbMap}
	defer db.Close()
	defer dbEnv.Close()

	repo := NewPostgresSchmubbleRepository(&db)
	if repo == nil {
		t.Fatal("expected non-nil repository")
	}
	if repo.db != &db {
		t.Fatal("expected repository db to be set correctly")
	}

	if !db.TableExists(models.SchmubbleGame{}) {
		t.Fatal("expected Game table to be created")
	}
	if !db.TableExists(models.SchmubbleParticipant{}) {
		t.Fatal("expected GameParticipant table to be created")
	}
	if !db.TableExists(models.SchmubbleMove{}) {
		t.Fatal("expected GameMove table to be created")
	}
}

func PostgresSchmubbleRepository_Create(t *testing.T) {
	tests := []struct {
		name         string
		game         *models.SchmubbleGame
		participants []models.SchmubbleParticipant
		wantErr      bool
	}{
		{
			name: "Create game with participants",
			game: &models.SchmubbleGame{
				ID: 1,
			},
			participants: []models.SchmubbleParticipant{
				{ParticipantID: 1, IsBot: false},
				{ParticipantID: 2, IsBot: true},
			},
			wantErr: false,
		},
		{
			name: "Transaction rollback on participant insert failure",
			game: &models.SchmubbleGame{
				ID: 2,
			},
			participants: []models.SchmubbleParticipant{
				{ParticipantID: 1, IsBot: false},
				// This participant will violate the unique constraint if we insert it twice
				{ParticipantID: 1, IsBot: false},
			},
			wantErr: true,
		},
		{
			name: "Transaction rollback on game nil value",
			game: nil,
			participants: []models.SchmubbleParticipant{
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

			repo := NewPostgresSchmubbleRepository(&db)

			err := repo.Create(tt.game, tt.participants)
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateGame() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				// Validate transaction rollback
				// No games should be created
				var count int
				gameTable := models.SchmubbleGame{}.TableName()
				if err = db.SelectOne(&count, "SELECT COUNT(*) FROM "+gameTable); err != nil {
					t.Errorf("failed to count games: %v", err)
					return
				}
				if count != 0 {
					t.Errorf("expected no games to be created, but found %d", count)
				}

				// No participants should be created
				var pCount int
				participantTable := models.SchmubbleParticipant{}.TableName()
				if err = db.SelectOne(&pCount, "SELECT COUNT(*) FROM "+participantTable); err != nil {
					t.Errorf("failed to count game participants: %v", err)
					return
				}
				if pCount != 0 {
					t.Errorf("expected no game participants to be created, but found %d", pCount)
				}
				return
			}

			// Validate game creation
			var createdGame models.SchmubbleGame
			err = db.SelectOne(&createdGame, "SELECT * FROM "+models.SchmubbleGame{}.TableName()+" WHERE id = $1", tt.game.ID)
			if err != nil {
				t.Errorf("failed to retrieve created game: %v", err)
			}
			// Validate participants creation
			for _, p := range tt.participants {
				var createdParticipant models.SchmubbleParticipant
				if err = db.SelectOne(&createdParticipant, "SELECT * FROM "+models.SchmubbleParticipant{}.TableName()+" WHERE game_id = $1 AND participant_id = $2 AND is_bot = $3",
					tt.game.ID, p.ParticipantID, p.IsBot); err != nil {
					t.Errorf("failed to retrieve created participant (participant_id=%d, is_bot=%v): %v", p.ParticipantID, p.IsBot, err)
				}
			}
		})
	}
}

func PostgresSchmubbleRepository_GetActiveGamesCountByCreatorId(t *testing.T) {
	tests := []struct {
		name          string
		existingGames []any
		userID        int64
		expectedCount int64
	}{
		{
			name: "No games for user",
			existingGames: []any{
				&models.SchmubbleGame{ID: 1, CreatorID: 2, Active: true},
				&models.SchmubbleGame{ID: 2, CreatorID: 3, Active: true},
			},
			userID:        1,
			expectedCount: 0,
		},
		{
			name: "Multiple games for user",
			existingGames: []any{
				&models.SchmubbleGame{ID: 1, CreatorID: 1, Active: true},
				&models.SchmubbleGame{ID: 2, CreatorID: 1, Active: true},
				&models.SchmubbleGame{ID: 3, CreatorID: 2, Active: true},
			},
			userID:        1,
			expectedCount: 2,
		},
		{
			name: "Inactive exist games for user",
			existingGames: []any{
				&models.SchmubbleGame{ID: 1, CreatorID: 1, Active: true},
				&models.SchmubbleGame{ID: 2, CreatorID: 1, Active: false},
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
				db.AddTable(models.SchmubbleGame{}),
			); err != nil {
				t.Fatalf("Failed to create Game table: %v", err)
			}

			if err := db.Insert(tt.existingGames...); err != nil {
				t.Fatalf("Failed to insert existing game: %v", err)
			}

			repo := NewPostgresSchmubbleRepository(&db)

			count, err := repo.GetActiveGamesCountByCreatorId(tt.userID)
			if err != nil {
				t.Fatalf("GetActiveGamesCountByCreatorId() error: %v", err)
			}

			if count != tt.expectedCount {
				t.Errorf("GetActiveGamesCountByCreatorId() = %d, want %d", count, tt.expectedCount)
			}
		})
	}
}

func PostgresSchmubbleRepository_GetParticipantsOfGame(t *testing.T) {
	tests := []struct {
		name                 string
		existingParticipants []any
		gameID               int64
		expectedParticipants []*models.SchmubbleParticipant
	}{
		{
			name: "Get participants for existing game",
			existingParticipants: []any{
				&models.SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: false, TurnOrder: 1},
				&models.SchmubbleParticipant{GameID: 1, ParticipantID: 2, IsBot: true, TurnOrder: 2},
				&models.SchmubbleParticipant{GameID: 2, ParticipantID: 3, IsBot: false, TurnOrder: 1},
			},
			gameID: 1,
			expectedParticipants: []*models.SchmubbleParticipant{
				{GameID: 1, ParticipantID: 1, IsBot: false, TurnOrder: 1},
				{GameID: 1, ParticipantID: 2, IsBot: true, TurnOrder: 2},
			},
		},
		{
			name: "No participants for non-existing game",
			existingParticipants: []any{
				&models.SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: false, TurnOrder: 1},
				&models.SchmubbleParticipant{GameID: 1, ParticipantID: 2, IsBot: true, TurnOrder: 2},
			},
			gameID:               2,
			expectedParticipants: []*models.SchmubbleParticipant{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresSchmubbleRepository(&db)

			if err := db.Insert(tt.existingParticipants...); err != nil {
				t.Fatalf("Failed to insert existing participants: %v", err)
			}

			participants, err := repo.GetGameParticipantsByGameID(tt.gameID)
			if err != nil {
				t.Fatalf("GetGameParticipantsByGameID() error: %v", err)
			}

			if len(participants) != len(tt.expectedParticipants) {
				t.Fatalf("GetParticipantsOfGame() returned %d participants, expected %d", len(participants), len(tt.expectedParticipants))
			}

			for i := range participants {
				if !reflect.DeepEqual(*participants[i], *tt.expectedParticipants[i]) {
					t.Errorf("GetParticipantsOfGame() = %+v, want %+v", participants[i], tt.expectedParticipants[i])
				}
			}
		})
	}
}

func TestGameService_GetGameById(t *testing.T) {
	tests := []struct {
		name           string
		gameID         int64
		exisitingGames []any
		expectedGame   *models.SchmubbleGame
	}{
		{
			name:   "Get existing game by ID",
			gameID: 1,
			exisitingGames: []any{
				&models.SchmubbleGame{
					ID:        1,
					CreatorID: 10,
					Active:    true,
					Started:   false,
				},
			},
			expectedGame: &models.SchmubbleGame{
				ID:        1,
				CreatorID: 10,
				Active:    true,
				Started:   false,
			},
		},
		{
			name:           "Get non-existing game by ID",
			gameID:         2,
			exisitingGames: []any{},
			expectedGame:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repos := NewPostgresSchmubbleRepository(&db)

			if err := db.Insert(tt.exisitingGames...); err != nil {
				t.Fatalf("Failed to insert existing games: %v", err)
			}

			game, err := repos.GetGameById(tt.gameID)
			if err != nil {
				t.Fatalf("GetGameById() error: %v", err)
			}
			if !reflect.DeepEqual(game, tt.expectedGame) {
				t.Errorf("GetGameById() = %+v, want %+v", game, tt.expectedGame)
			}
		})
	}
}

func TestPostgresSchmubbleRepository_GetStatisticsByUserID(t *testing.T) {
	tests := []struct {
		name          string
		existingStats []any
		userID        int64
		expectedStats *models.SchmubbleStatistics
	}{
		{
			name: "Statistics exist for user",
			existingStats: []any{
				&models.SchmubbleStatistics{UserID: 1, GamesPlayed: 10, GamesWon: 5},
			},
			userID: 1,
			expectedStats: &models.SchmubbleStatistics{
				UserID:      1,
				GamesPlayed: 10,
				GamesWon:    5,
			},
		},
		{
			name:          "No statistics for user",
			existingStats: []any{},
			userID:        2,
			expectedStats: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresSchmubbleRepository(&db)

			if err := db.Insert(tt.existingStats...); err != nil {
				t.Fatalf("Failed to insert existing statistics: %v", err)
			}

			stats, err := repo.GetStatisticsByUserID(tt.userID)
			if err != nil {
				t.Fatalf("GetStatisticsByUserID() error: %v", err)
			}

			if !reflect.DeepEqual(stats, tt.expectedStats) {
				t.Errorf("GetStatisticsByUserID() = %+v, want %+v", stats, tt.expectedStats)
			}
		})
	}
}

func TestPostgresSchmubbleRepository_GetGameMovesByGameID(t *testing.T) {
	tests := []struct {
		name          string
		existingMoves []any
		gameID        int64
		expectedMoves []*models.SchmubbleMove
	}{
		{
			name: "Moves exist for game",
			existingMoves: []any{
				&models.SchmubbleMove{ID: 1, GameID: 1, TurnOrderIndex: 1, Data: "move1"},
				&models.SchmubbleMove{ID: 2, GameID: 1, TurnOrderIndex: 2, Data: "move2"},
			},
			gameID: 1,
			expectedMoves: []*models.SchmubbleMove{
				{ID: 1, GameID: 1, TurnOrderIndex: 1, Data: "move1"},
				{ID: 2, GameID: 1, TurnOrderIndex: 2, Data: "move2"},
			},
		},
		{
			name:          "No moves for game",
			existingMoves: []any{},
			gameID:        2,
			expectedMoves: []*models.SchmubbleMove{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresSchmubbleRepository(&db)

			if err := db.Insert(tt.existingMoves...); err != nil {
				t.Fatalf("Failed to insert existing moves: %v", err)
			}

			moves, err := repo.GetGameMovesByGameID(tt.gameID)
			if err != nil {
				t.Fatalf("GetGameMovesByGameID() error: %v", err)
			}

			if len(moves) != len(tt.expectedMoves) {
				t.Fatalf("GetGameMovesByGameID() returned %d moves, expected %d", len(moves), len(tt.expectedMoves))
			}

			for i := range moves {
				if !reflect.DeepEqual(moves[i], tt.expectedMoves[i]) {
					t.Errorf("GetGameMovesByGameID() = %+v, want %+v", moves[i], tt.expectedMoves[i])
				}
			}
		})
	}
}

func TestPostgresSchmubbleRepository_GetGameInvitationsByUserID(t *testing.T) {
	tests := []struct {
		name            string
		existingInvites []any
		userID          int64
		expectedInvites []models.SchmubbleGame
	}{
		{
			name: "Get multiple invitations for user",
			existingInvites: []any{
				&models.SchmubbleGame{ID: 1},
				&models.SchmubbleGame{ID: 2},

				&models.SchmubbleParticipant{GameID: 1, ParticipantID: 1, InviteStatus: models.SchmubbleParticipantInvitePending},
				&models.SchmubbleParticipant{GameID: 2, ParticipantID: 1, InviteStatus: models.SchmubbleParticipantInvitePending},
				&models.SchmubbleParticipant{GameID: 3, ParticipantID: 2, InviteStatus: models.SchmubbleParticipantInvitePending},
			},
			userID: 1,
			expectedInvites: []models.SchmubbleGame{
				{ID: 1},
				{ID: 2},
			},
		},
		{
			name: "No invitations for user",
			existingInvites: []any{
				&models.SchmubbleGame{ID: 1},
				&models.SchmubbleParticipant{GameID: 1, ParticipantID: 2, InviteStatus: models.SchmubbleParticipantInvitePending},
			},
			userID:          1,
			expectedInvites: []models.SchmubbleGame{},
		},
		{
			name: "No pending invitations for user",
			existingInvites: []any{
				&models.SchmubbleGame{ID: 1},
				&models.SchmubbleParticipant{GameID: 1, ParticipantID: 2, InviteStatus: models.SchmubbleParticipantInviteAccepted},
			},
			userID:          1,
			expectedInvites: []models.SchmubbleGame{},
		},
		{
			name: "No invitations for user with same ID as bot",
			existingInvites: []any{
				&models.SchmubbleGame{ID: 1},
				&models.SchmubbleParticipant{GameID: 1, ParticipantID: 1, IsBot: true, InviteStatus: models.SchmubbleParticipantInvitePending},
			},
			userID:          1,
			expectedInvites: []models.SchmubbleGame{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresSchmubbleRepository(&db)
			if err := db.Insert(tt.existingInvites...); err != nil {
				t.Fatalf("Failed to insert existing invitations: %v", err)
			}

			invites, err := repo.GetGameInvitationsByUserID(tt.userID)
			if err != nil {
				t.Fatalf("GetGameInvitationByUserID() error: %v", err)
			}

			if !reflect.DeepEqual(invites, tt.expectedInvites) {
				t.Errorf("GetGameInvitationByUserID() = %+v, want %+v", invites, tt.expectedInvites)
			}
		})
	}
}
