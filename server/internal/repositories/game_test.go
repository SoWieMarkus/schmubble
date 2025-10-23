package repositories

import (
	"reflect"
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
				if err = db.SelectOne(&count, "SELECT COUNT(*) FROM "+gameTable); err != nil {
					t.Errorf("failed to count games: %v", err)
					return
				}
				if count != 0 {
					t.Errorf("expected no games to be created, but found %d", count)
				}

				// No participants should be created
				var pCount int
				participantTable := models.GameParticipant{}.TableName()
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

func TestPostgresGameRepository_GetActiveGamesCountByCreatorId(t *testing.T) {
	tests := []struct {
		name          string
		existingGames []any
		userID        int64
		expectedCount int64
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

			count := repo.GetActiveGamesCountByCreatorId(tt.userID)

			if count != tt.expectedCount {
				t.Errorf("GetActiveGamesCountByCreatorId() = %d, want %d", count, tt.expectedCount)
			}
		})
	}
}

func TestPostgresGameRepository_GetParticipantsOfGame(t *testing.T) {
	tests := []struct {
		name                 string
		existingParticipants []any
		gameID               int64
		expectedParticipants []models.GameParticipant
	}{
		{
			name: "Get participants for existing game",
			existingParticipants: []any{
				&models.GameParticipant{GameID: 1, ParticipantID: 1, IsBot: false, TurnOrder: 1},
				&models.GameParticipant{GameID: 1, ParticipantID: 2, IsBot: true, TurnOrder: 2},
				&models.GameParticipant{GameID: 2, ParticipantID: 3, IsBot: false, TurnOrder: 1},
			},
			gameID: 1,
			expectedParticipants: []models.GameParticipant{
				{GameID: 1, ParticipantID: 1, IsBot: false, TurnOrder: 1},
				{GameID: 1, ParticipantID: 2, IsBot: true, TurnOrder: 2},
			},
		},
		{
			name: "No participants for non-existing game",
			existingParticipants: []any{
				&models.GameParticipant{GameID: 1, ParticipantID: 1, IsBot: false, TurnOrder: 1},
				&models.GameParticipant{GameID: 1, ParticipantID: 2, IsBot: true, TurnOrder: 2},
			},
			gameID:               2,
			expectedParticipants: []models.GameParticipant{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresGameRepository(&db)

			if err := db.Insert(tt.existingParticipants...); err != nil {
				t.Fatalf("Failed to insert existing participants: %v", err)
			}

			participants := repo.GetParticipantsOfGame(tt.gameID)

			if len(participants) != len(tt.expectedParticipants) {
				t.Fatalf("GetParticipantsOfGame() returned %d participants, expected %d", len(participants), len(tt.expectedParticipants))
			}

			if !reflect.DeepEqual(participants, tt.expectedParticipants) {
				t.Errorf("GetParticipantsOfGame() = %+v, want %+v", participants, tt.expectedParticipants)
			}
		})
	}
}

func TestPostgresGameRepository_AbandonGame(t *testing.T) {
	tests := []struct {
		name     string
		existing []any
		gameID   int64
		wantErr  bool
	}{
		{
			name: "Abandon existing active game",
			existing: []any{
				&models.Game{
					ID:      1,
					Active:  true,
					Started: true,
				},
			},
			gameID:  1,
			wantErr: false,
		},
		{
			name:     "Abandon non-existing game",
			existing: []any{},
			gameID:   2,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresGameRepository(&db)

			if err := db.Insert(tt.existing...); err != nil {
				t.Fatalf("Failed to insert existing game: %v", err)
			}

			err := repo.AbandonGame(tt.gameID)
			if (err != nil) != tt.wantErr {
				t.Errorf("AbandonGame() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			game := models.Game{}
			if err := db.SelectOne(&game, "SELECT * FROM "+models.Game{}.TableName()+" WHERE id = $1", tt.gameID); err != nil {
				t.Errorf("failed to select game with id %d", tt.gameID)
			}
			if game.Active {
				t.Errorf("expected game to be inactive after abandonment")
			}
			if game.Started {
				t.Errorf("expected game to be not started after abandonment")
			}
		})
	}
}

func TestPostgresGameRepository_StartGame(t *testing.T) {
	tests := []struct {
		name     string
		existing []any
		gameID   int64
		wantErr  bool
	}{
		{
			name: "Start existing game",
			existing: []any{
				&models.Game{
					ID:      1,
					Active:  true,
					Started: false,
				},
			},
			gameID:  1,
			wantErr: false,
		},
		{
			name:     "Start non-existing game",
			existing: []any{},
			gameID:   2,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresGameRepository(&db)

			if err := db.Insert(tt.existing...); err != nil {
				t.Fatalf("Failed to insert existing game: %v", err)
			}

			err := repo.StartGame(tt.gameID)
			if (err != nil) != tt.wantErr {
				t.Errorf("StartGame() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			game := models.Game{}
			if err := db.SelectOne(&game, "SELECT * FROM "+models.Game{}.TableName()+" WHERE id = $1", tt.gameID); err != nil {
				t.Errorf("failed to select game with id %d", tt.gameID)
			}
			if !game.Active {
				t.Errorf("expected game to be active after starting")
			}
			if !game.Started {
				t.Errorf("expected game to be started after starting")
			}
		})
	}
}

func TestPostgresGameRepository_EndGame(t *testing.T) {
	tests := []struct {
		name     string
		existing []any
		gameID   int64
		wantErr  bool
	}{
		{
			name: "End existing game",
			existing: []any{
				&models.Game{
					ID:      1,
					Active:  true,
					Started: true,
				},
			},
			gameID:  1,
			wantErr: false,
		},
		{
			name:     "End non-existing game",
			existing: []any{},
			gameID:   2,
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresGameRepository(&db)

			if err := db.Insert(tt.existing...); err != nil {
				t.Fatalf("Failed to insert existing game: %v", err)
			}

			err := repo.EndGame(tt.gameID)
			if (err != nil) != tt.wantErr {
				t.Errorf("StartGame() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr {
				return
			}

			game := models.Game{}
			if err := db.SelectOne(&game, "SELECT * FROM "+models.Game{}.TableName()+" WHERE id = $1", tt.gameID); err != nil {
				t.Errorf("failed to select game with id %d", tt.gameID)
			}
			if game.Active {
				t.Errorf("expected game to be inactive after ending")
			}
			if !game.Started {
				t.Errorf("expected game to have started flag after ending")
			}
		})
	}
}

func TestGameService_GetGameById(t *testing.T) {
	tests := []struct {
		name           string
		gameID         int64
		exisitingGames []any
		expectedGame   *models.Game
	}{
		{
			name:   "Get existing game by ID",
			gameID: 1,
			exisitingGames: []any{
				&models.Game{
					ID:        1,
					CreatorID: 10,
					Active:    true,
					Started:   false,
				},
			},
			expectedGame: &models.Game{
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

			repos := NewPostgresGameRepository(&db)

			if err := db.Insert(tt.exisitingGames...); err != nil {
				t.Fatalf("Failed to insert existing games: %v", err)
			}

			game := repos.GetGameById(tt.gameID)
			if !reflect.DeepEqual(game, tt.expectedGame) {
				t.Errorf("GetGameById() = %+v, want %+v", game, tt.expectedGame)
			}
		})
	}
}

func TestPostgresGameRepository_GameExists(t *testing.T) {
	tests := []struct {
		name           string
		existingGames  []any
		gameID         int64
		expectedExists bool
	}{
		{
			name: "Game exists",
			existingGames: []any{
				&models.Game{ID: 1},
				&models.Game{ID: 2},
			},
			gameID:         1,
			expectedExists: true,
		},
		{
			name: "Game does not exist",
			existingGames: []any{
				&models.Game{ID: 1},
				&models.Game{ID: 2},
			},
			gameID:         3,
			expectedExists: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresGameRepository(&db)
			if err := db.Insert(tt.existingGames...); err != nil {
				t.Fatalf("Failed to insert existing games: %v", err)
			}

			exists := repo.GameExists(tt.gameID)
			if exists != tt.expectedExists {
				t.Errorf("GameExists() = %v, want %v", exists, tt.expectedExists)
			}
		})
	}
}

func TestPostgresGameRepository_GetGameInivations(t *testing.T) {
	tests := []struct {
		name     string
		data     []any
		expected []models.GameWithCreator
		userID   int64
	}{
		{
			name: "Get game invitations for user",
			data: []any{
				&models.Game{
					ID:        1,
					CreatorID: 1,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 2,
					IsBot:         false,
					InviteStatus:  models.GameParticipantInvitePending,
				},
				&models.UserProfile{
					UserID:      1,
					DisplayName: "CreatorUser",
					Avatar:      "default",
					Online:      false,
					Elo:         1500,
				},
			},
			expected: []models.GameWithCreator{
				{
					Game: models.Game{
						ID:        1,
						CreatorID: 1,
					},
					CreatorDisplayName: "CreatorUser",
					CreatorAvatar:      "default",
					CreatorElo:         1500,
					CreatorOnline:      false,
				},
			},
			userID: 2,
		},
		{
			name: "User does not get invitations for bot with same id",
			data: []any{
				&models.Game{
					ID:        1,
					CreatorID: 1,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 2,
					IsBot:         true,
					InviteStatus:  models.GameParticipantInvitePending,
				},
				&models.UserProfile{
					UserID:      1,
					DisplayName: "CreatorUser",
					Avatar:      "default",
					Online:      false,
					Elo:         1500,
				},
			},
			expected: []models.GameWithCreator{},
			userID:   2,
		},
		{
			name: "User does not have invitations",
			data: []any{
				&models.Game{
					ID:        1,
					CreatorID: 1,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 3,
					IsBot:         true,
					InviteStatus:  models.GameParticipantInvitePending,
				},
				&models.UserProfile{
					UserID:      1,
					DisplayName: "CreatorUser",
					Avatar:      "default",
					Online:      false,
					Elo:         1500,
				},
			},
			expected: []models.GameWithCreator{},
			userID:   2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresGameRepository(&db)

			if err := db.Insert(tt.data...); err != nil {
				t.Fatalf("Failed to insert test data: %v", err)
			}

			invitations := repo.GetGameInvitations(2)
			if !reflect.DeepEqual(invitations, tt.expected) {
				t.Errorf("GetGameInvitations() = %+v, want %+v", invitations, tt.expected)
			}
		})
	}
}

func TestPostgresGameRepository_GetRunningGamesOfUser(t *testing.T) {
	tests := []struct {
		name         string
		userID       int64
		existingData []any
		expected     []models.GameWithParticipantProfiles
	}{
		{
			name:   "Get game details for existing game",
			userID: 1,
			existingData: []any{
				&models.Game{
					ID:        1,
					CreatorID: 1,
					Active:    true,
					Started:   true,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 1,
					IsBot:         false,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 2,
					IsBot:         false,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 1,
					IsBot:         true,
				},
				&models.Bot{
					ID:     1,
					Name:   "BotOne",
					Avatar: "bot_avatar",
				},
				&models.UserProfile{
					UserID:      1,
					DisplayName: "CreatorUser",
					Avatar:      "default",
					Online:      false,
					Elo:         1500,
				},
				&models.UserProfile{
					UserID:      2,
					DisplayName: "ParticipantUser",
					Avatar:      "avatar2",
					Online:      true,
					Elo:         1600,
				},
			},
			expected: []models.GameWithParticipantProfiles{
				{
					Game: models.Game{
						ID:        1,
						CreatorID: 1,
						Active:    true,
						Started:   true,
					},
					Participants: []models.GameParticipantProfile{
						{
							GameParticipant: models.GameParticipant{
								GameID:        1,
								ParticipantID: 1,
								IsBot:         false,
							},
							ParticipantDisplayName: "CreatorUser",
							ParticipantAvatar:      "default",
							ParticipantOnline:      false,
						},
						{
							GameParticipant: models.GameParticipant{
								GameID:        1,
								ParticipantID: 1,
								IsBot:         true,
							},
							ParticipantDisplayName: "BotOne",
							ParticipantAvatar:      "bot_avatar",
							// Expect bots to always be online
							ParticipantOnline: true,
						},
						{
							GameParticipant: models.GameParticipant{
								GameID:        1,
								ParticipantID: 2,
								IsBot:         false,
							},
							ParticipantDisplayName: "ParticipantUser",
							ParticipantAvatar:      "avatar2",
							ParticipantOnline:      true,
						},
					},
				},
			},
		},
		{
			name:         "Get game details for non-existing game",
			userID:       2,
			existingData: []any{},
			expected:     []models.GameWithParticipantProfiles{},
		},
		{
			name:   "Do not get game details when user is not a participant",
			userID: 999,
			existingData: []any{
				&models.Game{
					ID:        1,
					CreatorID: 1,
					Active:    true,
					Started:   true,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 1,
					IsBot:         false,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 2,
					IsBot:         false,
				},
				&models.UserProfile{
					UserID:      1,
					DisplayName: "CreatorUser",
					Avatar:      "default",
					Online:      false,
					Elo:         1500,
				},
				&models.UserProfile{
					UserID:      2,
					DisplayName: "ParticipantUser",
					Avatar:      "avatar2",
					Online:      true,
					Elo:         1600,
				},
			},
			expected: []models.GameWithParticipantProfiles{},
		},
		{
			name:   "Find multiple games for user",
			userID: 1,
			existingData: []any{
				&models.Game{
					ID:        1,
					CreatorID: 1,
					Active:    true,
					Started:   true,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 1,
					IsBot:         false,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 1,
					IsBot:         true,
				},
				&models.Game{
					ID:        2,
					CreatorID: 1,
					Active:    true,
					Started:   true,
				},
				&models.GameParticipant{
					GameID:        2,
					ParticipantID: 1,
					IsBot:         false,
				},
				&models.GameParticipant{
					GameID:        2,
					ParticipantID: 1,
					IsBot:         true,
				},
				&models.UserProfile{
					UserID:      1,
					DisplayName: "CreatorUser",
					Avatar:      "default",
					Online:      false,
					Elo:         1500,
				},
				&models.Bot{
					ID:     1,
					Name:   "BotOne",
					Avatar: "bot_avatar",
				},
			},
			expected: []models.GameWithParticipantProfiles{
				{
					Game: models.Game{
						ID:        1,
						CreatorID: 1,
						Active:    true,
						Started:   true,
					},
					Participants: []models.GameParticipantProfile{
						{
							GameParticipant: models.GameParticipant{
								GameID:        1,
								ParticipantID: 1,
								IsBot:         false,
							},
							ParticipantDisplayName: "CreatorUser",
							ParticipantAvatar:      "default",
							ParticipantOnline:      false,
						},
						{
							GameParticipant: models.GameParticipant{
								GameID:        1,
								ParticipantID: 1,
								IsBot:         true,
							},
							ParticipantDisplayName: "BotOne",
							ParticipantAvatar:      "bot_avatar",
							// Expect bots to always be online
							ParticipantOnline: true,
						},
					},
				},
				{
					Game: models.Game{
						ID:        2,
						CreatorID: 1,
						Active:    true,
						Started:   true,
					},
					Participants: []models.GameParticipantProfile{
						{
							GameParticipant: models.GameParticipant{
								GameID:        2,
								ParticipantID: 1,
								IsBot:         false,
							},
							ParticipantDisplayName: "CreatorUser",
							ParticipantAvatar:      "default",
							ParticipantOnline:      false,
						},
						{
							GameParticipant: models.GameParticipant{
								GameID:        2,
								ParticipantID: 1,
								IsBot:         true,
							},
							ParticipantDisplayName: "BotOne",
							ParticipantAvatar:      "bot_avatar",
							// Expect bots to always be online
							ParticipantOnline: true,
						},
					},
				},
			},
		},
		{
			name:   "Do not get game details when there is a bot with the same id as the user",
			userID: 2,
			existingData: []any{
				&models.Game{
					ID:        1,
					CreatorID: 1,
					Active:    true,
					Started:   true,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 1,
					IsBot:         false,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 2,
					IsBot:         true,
				},
				&models.UserProfile{
					UserID:      1,
					DisplayName: "CreatorUser",
					Avatar:      "default",
					Online:      false,
					Elo:         1500,
				},
				&models.Bot{
					ID:     2,
					Name:   "BotWithUserID",
					Avatar: "bot_avatar",
				},
			},
			expected: []models.GameWithParticipantProfiles{},
		},
		{
			name:   "Only get active games",
			userID: 1,
			existingData: []any{
				&models.Game{
					ID:        1,
					CreatorID: 1,
					Active:    false,
					Started:   false,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 1,
					IsBot:         false,
				},
				&models.GameParticipant{
					GameID:        1,
					ParticipantID: 1,
					IsBot:         true,
				},
				&models.Game{
					ID:        2,
					CreatorID: 1,
					Active:    true,
					Started:   true,
				},
				&models.GameParticipant{
					GameID:        2,
					ParticipantID: 1,
					IsBot:         false,
				},
				&models.GameParticipant{
					GameID:        2,
					ParticipantID: 1,
					IsBot:         true,
				},
				&models.UserProfile{
					UserID:      1,
					DisplayName: "CreatorUser",
					Avatar:      "default",
					Online:      false,
					Elo:         1500,
				},
				&models.Bot{
					ID:     1,
					Name:   "BotOne",
					Avatar: "bot_avatar",
				},
			},
			expected: []models.GameWithParticipantProfiles{
				{
					Game: models.Game{
						ID:        2,
						CreatorID: 1,
						Active:    true,
						Started:   true,
					},
					Participants: []models.GameParticipantProfile{
						{
							GameParticipant: models.GameParticipant{
								GameID:        2,
								ParticipantID: 1,
								IsBot:         false,
							},
							ParticipantDisplayName: "CreatorUser",
							ParticipantAvatar:      "default",
							ParticipantOnline:      false,
						},
						{
							GameParticipant: models.GameParticipant{
								GameID:        2,
								ParticipantID: 1,
								IsBot:         true,
							},
							ParticipantDisplayName: "BotOne",
							ParticipantAvatar:      "bot_avatar",
							// Expect bots to always be online
							ParticipantOnline: true,
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dbEnv := testlib.SQLite(t)
			db := db.Database{DbMap: dbEnv.DbMap}
			defer db.Close()
			defer dbEnv.Close()

			repo := NewPostgresGameRepository(&db)

			if err := db.Insert(tt.existingData...); err != nil {
				t.Fatalf("Failed to insert test data: %v", err)
			}

			details := repo.GetRunningGamesOfUser(tt.userID)

			if !reflect.DeepEqual(details, tt.expected) {
				t.Errorf("GetRunningGamesOfUser() = %+v, want %+v", details, tt.expected)
			}
		})
	}
}
