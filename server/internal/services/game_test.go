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
		userId                   int64
		options                  CreateGameOptions
		expectedError            error
		expectedGame             *models.Game
		expectedGameParticipants []models.GameParticipant
		botIdExists              map[int64]bool
		userIdExists             map[int64]bool
		createdGameCount         int64
	}{
		{
			name:   "not enough participants",
			userId: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{},
				Language:     dictionary.LanguageCodeEN,
			},
			userIdExists: map[int64]bool{
				1: true,
			},
			expectedError: ErrGameServiceNotEnoughParticipants,
		},
		{
			name:   "too many participants",
			userId: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 2},
					{IsBot: false, ID: 3},
					{IsBot: false, ID: 4},
					{IsBot: false, ID: 5},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIdExists: map[int64]bool{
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
			userId: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIdExists: map[int64]bool{
				1: false,
				2: true,
			},
			expectedError: ErrGameServiceCreatorNotFound,
		},
		{
			name:   "user has reached max active games",
			userId: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIdExists: map[int64]bool{
				1: true,
				2: true,
			},
			createdGameCount: MaxGamesPerCreator + 1,
			expectedError:    ErrGameServiceMaxActiveGamesReached,
		},
		{
			name:   "participant user does not exist",
			userId: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIdExists: map[int64]bool{
				1: true,
				2: false,
			},
			expectedError: ErrGameServiceParticipantDoesNotExist(2, false),
		},
		{
			name:   "participant bot does not exists",
			userId: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: true, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIdExists: map[int64]bool{
				1: true,
			},
			botIdExists: map[int64]bool{
				2: false,
			},
			expectedError: ErrGameServiceParticipantDoesNotExist(2, true),
		},
		{
			name:   "duplicate participant",
			userId: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: true, ID: 2},
					{IsBot: true, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIdExists: map[int64]bool{
				1: true,
			},
			botIdExists: map[int64]bool{
				2: true,
			},
			expectedError: ErrGameServiceDuplicateParticipant(2, true),
		},
		{
			name:   "duplicate participant (creator)",
			userId: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 1},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIdExists: map[int64]bool{
				1: true,
			},
			botIdExists: map[int64]bool{
				2: false,
			},
			expectedError: ErrGameServiceDuplicateParticipant(1, false),
		},
		{
			name:   "invalid language code",
			userId: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 1},
				},
				Language: "invalid_code",
			},
			userIdExists: map[int64]bool{
				1: true,
			},
			botIdExists: map[int64]bool{
				2: false,
			},
			expectedError: ErrGameServiceInvalidLanguageCode,
		},
		{
			name:   "valid request",
			userId: 1,
			options: CreateGameOptions{
				Participants: []CreateGameOptionsParticipant{
					{IsBot: false, ID: 2},
					{IsBot: true, ID: 2},
				},
				Language: dictionary.LanguageCodeEN,
			},
			userIdExists: map[int64]bool{
				1: true,
				2: true,
			},
			botIdExists: map[int64]bool{
				2: true,
			},
			expectedGame: &models.Game{
				CreatorID: 1,
				Active:    true,
				Started:   false,
			},
			expectedGameParticipants: []models.GameParticipant{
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
			mockGameRepo := &testRepos.MockGameRepository{
				MockCreateGameFunc: func(game *models.Game, participants []models.GameParticipant) error {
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
				MockUserWithIdExists: tt.userIdExists,
			}
			mockBotRepo := &testRepos.MockBotRepository{
				MockBotWithIdExists: tt.botIdExists,
			}
			mockEventBus := testlib.NewMockEventBus()

			gameService := NewGameService(mockEventBus, mockGameRepo, mockUserRepo, mockBotRepo)

			err := gameService.CreateGame(tt.userId, tt.options)

			if !testlib.CompareErrors(err, tt.expectedError) {
				t.Errorf("CreateGame() error = %v, want %v", err, tt.expectedError)
			}

			if tt.expectedError != nil {
				return
			}

			publishedEvents := mockEventBus.GetPublishedEvents()
			if len(publishedEvents) == 0 {
				t.Errorf("Expected at least one event to be published, got none")
			}

			// Verify that GameCreated event was published
			event := publishedEvents[0]
			expectedEvent := events.GameCreated{GameID: tt.expectedGame.ID, CreatorID: tt.userId}
			if !reflect.DeepEqual(event, expectedEvent) {
				t.Errorf("Expected event = %v, got = %v", expectedEvent, event)
			}
		})
	}
}
