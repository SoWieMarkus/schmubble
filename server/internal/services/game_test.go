package services

import (
	"reflect"
	"testing"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/server/internal/events"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/testlib"
	testRepos "github.com/SoWieMarkus/schmubble/server/testlib/repositories"
)

func TestGameService_NewGameService(t *testing.T) {
	events := &testlib.MockEventBus{}
	gameRepository := &testRepos.MockGameRepository{}
	userRepository := &testRepos.MockUserRepository{}
	botRepository := &testRepos.MockBotRepository{}

	service := NewGameService(events, gameRepository, userRepository, botRepository)

	if service == nil {
		t.Fatal("expected non-nil GameService")
	}
	if service.events != events {
		t.Fatal("expected events to be set correctly")
	}
	if service.games != gameRepository {
		t.Fatal("expected games to be set correctly")
	}
	if service.users != userRepository {
		t.Fatal("expected users to be set correctly")
	}
	if service.bots != botRepository {
		t.Fatal("expected bots to be set correctly")
	}
}

func TestGameService_CreateGame(t *testing.T) {
	tests := []struct {
		name                     string
		userID                   int64
		options                  CreateGameOptions
		expectedError            error
		expectedGame             *models.Game
		expectedGameParticipants []*models.GameParticipant
		botIDExists              map[int64]bool
		userIDExists             map[int64]bool
		createdGameCount         int64
	}{
		{
			name:   "not enough participants",
			userID: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{},
				Language:     dictionary.LanguageCodeEN,
			},
			userIDExists: map[int64]bool{
				1: true,
			},
			expectedError: ErrGameServiceNotEnoughParticipants,
		},
		{
			name:   "too many participants",
			userID: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 2},
					{IsBot: false, ID: 3},
					{IsBot: false, ID: 4},
					{IsBot: false, ID: 5},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIDExists: map[int64]bool{
				1: true,
				2: true,
				3: true,
				4: true,
				5: true,
			},
			expectedError: ErrGameServiceTooManyParticipants,
		},
		{
			name:   "creator does not exist",
			userID: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIDExists: map[int64]bool{
				1: false,
				2: true,
			},
			expectedError: ErrGameServiceCreatorNotFound,
		},
		{
			name:   "user has reached max active games",
			userID: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIDExists: map[int64]bool{
				1: true,
				2: true,
			},
			createdGameCount: MaxGamesPerCreator + 1,
			expectedError:    ErrGameServiceMaxActiveGamesReached,
		},
		{
			name:   "participant user does not exist",
			userID: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIDExists: map[int64]bool{
				1: true,
				2: false,
			},
			expectedError: ErrGameServiceParticipantDoesNotExist(2, false),
		},
		{
			name:   "participant bot does not exists",
			userID: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: true, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIDExists: map[int64]bool{
				1: true,
			},
			botIDExists: map[int64]bool{
				2: false,
			},
			expectedError: ErrGameServiceParticipantDoesNotExist(2, true),
		},
		{
			name:   "duplicate participant",
			userID: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: true, ID: 2},
					{IsBot: true, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIDExists: map[int64]bool{
				1: true,
			},
			botIDExists: map[int64]bool{
				2: true,
			},
			expectedError: ErrGameServiceDuplicateParticipant(2, true),
		},
		{
			name:   "duplicate participant (creator)",
			userID: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 1},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIDExists: map[int64]bool{
				1: true,
			},
			botIDExists: map[int64]bool{
				2: false,
			},
			expectedError: ErrGameServiceDuplicateParticipant(1, false),
		},
		{
			name:   "invalid language code",
			userID: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 1},
				},
				Language: "invalid_code",
			},
			userIDExists: map[int64]bool{
				1: true,
			},
			botIDExists: map[int64]bool{
				2: false,
			},
			expectedError: ErrGameServiceInvalidLanguageCode,
		},
		{
			name:   "valid request",
			userID: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 2},
					{IsBot: true, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIDExists: map[int64]bool{
				1: true,
				2: true,
			},
			botIDExists: map[int64]bool{
				2: true,
			},
			expectedGame: &models.Game{
				CreatorID: 1,
				Active:    true,
				Started:   false,
				Language:  dictionary.LanguageCodeEN,
			},
			expectedGameParticipants: []*models.GameParticipant{
				{
					ParticipantID: 2,
					IsBot:         false,
					InviteStatus:  models.GameParticipantInvitePending,
					TurnOrder:     1,
				},
				// Expect bot to auto-accept
				{
					ParticipantID: 2,
					IsBot:         true,
					InviteStatus:  models.GameParticipantInviteAccepted,
					TurnOrder:     2,
				},
				// Expect creator to auto-accept
				{
					ParticipantID: 1,
					IsBot:         false,
					InviteStatus:  models.GameParticipantInviteAccepted,
					TurnOrder:     3,
				},
			},
			expectedError: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			createCalled := false
			mockGameRepo := &testRepos.MockGameRepository{
				MockCreateGameFunc: func(game *models.Game, participants []*models.GameParticipant) error {
					createCalled = true
					if !reflect.DeepEqual(game, tt.expectedGame) {
						t.Errorf("CreateGame() game = %v, want %v", game, tt.expectedGame)
					}
					if !reflect.DeepEqual(participants, tt.expectedGameParticipants) {
						t.Errorf("CreateGame() participants = %v, want %v", participants, tt.expectedGameParticipants)
					}
					return nil
				},
				MockActiveGamesCountByCreatorId: tt.createdGameCount,
			}
			mockUserRepo := &testRepos.MockUserRepository{
				MockUserWithIdExists: tt.userIDExists,
			}
			mockBotRepo := &testRepos.MockBotRepository{
				MockBotWithIdExists: tt.botIDExists,
			}
			mockEventBus := testlib.NewMockEventBus()

			gameService := NewGameService(mockEventBus, mockGameRepo, mockUserRepo, mockBotRepo)

			err := gameService.CreateGame(tt.userID, tt.options)
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("CreateGame() error = %v, want %v", err, tt.expectedError)
			}

			if tt.expectedError != nil {
				if createCalled {
					t.Errorf("Expected AnswerGameInvitation not to be called, but it was")
				}
				if len(mockEventBus.GetPublishedEvents()) != 0 {
					t.Errorf("Expected no events to be published, but some were")
				}
				return
			}

			if !createCalled {
				t.Errorf("Expected CreateGame to be called, but it was not")
			}

			publishedEvents := mockEventBus.GetPublishedEvents()
			if len(publishedEvents) == 0 {
				t.Errorf("Expected at least one event to be published, got none")
			}

			// Verify that GameCreated event was published
			event := publishedEvents[0]
			expectedEvent := events.GameCreated{GameID: tt.expectedGame.ID, CreatorID: tt.userID}
			if !reflect.DeepEqual(event, expectedEvent) {
				t.Errorf("Expected event = %v, got = %v", expectedEvent, event)
			}
		})
	}
}

func TestGameService_AnswerGameInvitation(t *testing.T) {
	tests := []struct {
		name          string
		gameID        int64
		userID        int64
		accept        bool
		existingGames map[int64]*models.Game
		expectedError error
		answerCalled  bool
	}{
		{
			name:          "game not found",
			gameID:        1,
			userID:        1,
			accept:        true,
			existingGames: map[int64]*models.Game{
				// No games
			},
			expectedError: ErrGameServiceGameNotFound,
		},
		{
			name:   "game is running",
			gameID: 1,
			userID: 1,
			accept: true,
			existingGames: map[int64]*models.Game{
				1: {ID: 1, Active: true, Started: true},
			},
			expectedError: ErrGameServiceGameIsNotWaitingForParticipants,
		},
		{
			name:   "valid answer invitation",
			gameID: 1,
			userID: 1,
			accept: true,
			existingGames: map[int64]*models.Game{
				1: {ID: 1, Active: true, Started: false},
			},
			expectedError: nil,
			answerCalled:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			answerCalled := false
			mockGameRepo := &testRepos.MockGameRepository{
				MockGameById: tt.existingGames,
				MockAnswerGameInvitation: func(gameID int64, userID int64, accept bool) error {
					if gameID != tt.gameID || userID != tt.userID || accept != tt.accept {
						t.Errorf("AnswerGameInvitation() called with gameID=%d, userID=%d, accept=%v; want gameID=%d, userID=%d, accept=%v",
							gameID, userID, accept, tt.gameID, tt.userID, tt.accept)
					}
					answerCalled = true
					return nil
				},
			}
			mockUserRepo := &testRepos.MockUserRepository{}
			mockBotRepo := &testRepos.MockBotRepository{}
			mockEventBus := testlib.NewMockEventBus()

			gameService := NewGameService(mockEventBus, mockGameRepo, mockUserRepo, mockBotRepo)

			err := gameService.AnswerGameInvitation(tt.gameID, tt.userID, tt.accept)
			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("AnswerGameInvitation() error = %v, want %v", err, tt.expectedError)
			}

			if tt.expectedError != nil {
				if answerCalled {
					t.Errorf("Expected AnswerGameInvitation not to be called, but it was")
				}
				if len(mockEventBus.GetPublishedEvents()) != 0 {
					t.Errorf("Expected no events to be published, but some were")
				}
				return
			}

			if answerCalled != tt.answerCalled {
				t.Errorf("Expected AnswerGameInvitation called = %v, got %v", tt.answerCalled, answerCalled)
			}

			publishedEvents := mockEventBus.GetPublishedEvents()
			if len(publishedEvents) == 0 {
				t.Errorf("Expected at least one event to be published, got none")
			}

			// Verify that GameCreated event was published
			event := publishedEvents[0]
			expectedEvent := events.GameInvitationAnswered{GameID: tt.gameID, UserID: tt.userID, Accepted: tt.accept}
			if !reflect.DeepEqual(event, expectedEvent) {
				t.Errorf("Expected event = %v, got = %v", expectedEvent, event)
			}
		})
	}
}
