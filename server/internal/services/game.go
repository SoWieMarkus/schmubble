package services

import (
	"fmt"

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

type CreateGameOptions struct {
	Participants []struct {
		IsBot bool
		ID    int64
	}
	Language dictionary.LanguageCode
}

func (s *GameService) CreateGame(userId int64, options CreateGameOptions) error {
	// Check if the user has reached the maximum number of active games that the user created
	activeGamesCount, err := s.games.GetActiveGamesCountByCreatorId(userId)
	if err != nil {
		return fmt.Errorf("failed to select active games count: %w", err)
	}
	if activeGamesCount >= MaxGamesPerCreator {
		return fmt.Errorf("user has reached the maximum number of active games they can create")
	}

	participants := []models.GameParticipant{}
	// Validate all participants
	for _, participant := range options.Participants {
		if !participant.IsBot {
			user, err := s.users.GetUserById(participant.ID)
			if err != nil {
				return fmt.Errorf("failed to get user by id %d: %w", participant.ID, err)
			}
			participants = append(participants, models.GameParticipant{
				ParticipantID: user.ID,
				IsBot:         false,
				InviteStatus:  models.GameParticipantInvitePending,
			})
			continue
		}
		bot, err := s.bots.GetBotById(participant.ID)
		if err != nil {
			return fmt.Errorf("failed to get bot by id %d: %w", participant.ID, err)
		}
		// Auto accept bot participants
		participants = append(participants, models.GameParticipant{
			ParticipantID: bot.ID,
			IsBot:         true,
			InviteStatus:  models.GameParticipantInviteAccepted,
		})
	}

	// Create participant for the creator and auto-accept
	participants = append(participants, models.GameParticipant{
		ParticipantID: userId,
		IsBot:         false,
		InviteStatus:  models.GameParticipantInviteAccepted,
	})

	game := &models.Game{
		CreatorID: userId,
		Active:    true,
		Started:   false,
	}

	if err := s.games.CreateGame(game, participants); err != nil {
		return fmt.Errorf("failed to create game: %w", err)
	}
	return nil
}
