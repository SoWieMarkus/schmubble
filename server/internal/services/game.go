package services

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/server/internal/events"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/internal/repositories"
)

type GameService struct {
	events events.EventBusInterface
	games  repositories.GameRepository
	users  repositories.UserRepository
	bots   repositories.BotRepository
}

func NewGameService(
	events events.EventBusInterface,
	games repositories.GameRepository,
	users repositories.UserRepository,
	bots repositories.BotRepository,
) *GameService {
	return &GameService{events: events, games: games, users: users, bots: bots}
}

const MaxGamesPerCreator = 10
const MinParticipants = 1
const MaxParticipants = 3

type CreateGameOptionsParticipant struct {
	IsBot bool
	ID    int64
}

type CreateGameOptions struct {
	Participants []CreateGameOptionsParticipant
	Language     dictionary.LanguageCode
}

var (
	ErrGameServiceNotEnoughParticipants   = fmt.Errorf("a minimum of %d participants is required (excluding the creator)", MinParticipants)
	ErrGameServiceTooManyParticipants     = fmt.Errorf("a maximum of %d participants is allowed (excluding the creator)", MaxParticipants)
	ErrGameServiceCreatorNotFound         = errors.New("creator does not exist")
	ErrGameServiceMaxActiveGamesReached   = errors.New("user has reached the maximum number of active games they can create")
	ErrGameServiceInvalidLanguageCode     = errors.New("invalid language code")
	ErrGameServiceParticipantDoesNotExist = func(participantId int64, isBot bool) error {
		return fmt.Errorf("participant with id %d does not exist (isBot: %t)", participantId, isBot)
	}
	ErrGameServiceDuplicateParticipant = func(participantId int64, isBot bool) error {
		return fmt.Errorf("duplicate participant with id %d (isBot: %t)", participantId, isBot)
	}
	ErrGameServiceUnknown = errors.New("unknown error occurred")
)

func (s *GameService) CreateGame(userId int64, options CreateGameOptions) error {
	if len(options.Participants) < MinParticipants {
		return ErrGameServiceNotEnoughParticipants
	}

	if len(options.Participants) > MaxParticipants {
		return ErrGameServiceTooManyParticipants
	}
	if _, ok := dictionary.Languages[options.Language]; !ok {
		return ErrGameServiceInvalidLanguageCode
	}

	// Check that the creator exists
	if !s.users.UserWithIdExists(userId) {
		return ErrGameServiceCreatorNotFound
	}

	// Check if the user has reached the maximum number of active games that the user created
	activeGamesCount := s.games.GetActiveGamesCountByCreatorId(userId)
	if activeGamesCount >= MaxGamesPerCreator {
		return ErrGameServiceMaxActiveGamesReached
	}

	// Store found participants to prevent duplicates
	foundParticipant := make(map[string]bool)
	// Mark creator as found to prevent duplicates
	creatorKey := fmt.Sprintf("%t-%d", false, userId)
	foundParticipant[creatorKey] = true

	validatedParticipants := []models.GameParticipant{}
	// Validate all participants exist
	index := 1
	for _, participant := range options.Participants {
		if participant.IsBot && !s.bots.BotWithIdExists(participant.ID) {
			return ErrGameServiceParticipantDoesNotExist(participant.ID, participant.IsBot)
		}
		if !participant.IsBot && !s.users.UserWithIdExists(participant.ID) {
			return ErrGameServiceParticipantDoesNotExist(participant.ID, participant.IsBot)
		}

		// Check if a participant does already exists
		key := fmt.Sprintf("%t-%d", participant.IsBot, participant.ID)
		if _, exists := foundParticipant[key]; exists {
			return ErrGameServiceDuplicateParticipant(participant.ID, participant.IsBot)
		}
		foundParticipant[key] = true

		inviteStatus := models.GameParticipantInvitePending
		if participant.IsBot {
			// Set invite status for bots to auto-accept
			inviteStatus = models.GameParticipantInviteAccepted
		}

		validatedParticipant := models.GameParticipant{
			ParticipantID: participant.ID,
			IsBot:         participant.IsBot,
			InviteStatus:  inviteStatus,
			TurnOrder:     index,
		}
		validatedParticipants = append(validatedParticipants, validatedParticipant)
		index++
	}

	// Create participant for the creator and auto-accept
	validatedParticipants = append(validatedParticipants, models.GameParticipant{
		ParticipantID: userId,
		IsBot:         false,
		InviteStatus:  models.GameParticipantInviteAccepted,
		TurnOrder:     index,
	})

	game := &models.Game{
		CreatorID: userId,
		Active:    true,
		Started:   false,
	}

	if err := s.games.CreateGame(game, validatedParticipants); err != nil {
		return ErrGameServiceUnknown
	}

	slog.Info("created new game", "game_id", game.ID, "creator_id", userId, "participants", len(validatedParticipants))

	gameCreatedEvent := events.GameCreated{GameID: game.ID, CreatorID: userId}
	s.events.Publish(gameCreatedEvent)

	return nil
}
