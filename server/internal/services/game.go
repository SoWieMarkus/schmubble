package services

import (
	"fmt"
	"time"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/server/internal/db"
	"github.com/SoWieMarkus/schmubble/server/internal/db/models"
	"github.com/SoWieMarkus/schmubble/server/internal/db/repositories"
)

const MaxGamesPerPlayer = 10

type GameService struct {
	db                        *db.Database
	playerRepository          repositories.PlayerRepository
	gameRepository            repositories.GameRepository
	botRepository             repositories.BotRepository
	gameParticipantRepository repositories.GameParticipantRepository
}

type Participant struct {
	ID    int64
	IsBot bool
}

type NewGameOptions struct {
	CreatorID    int64
	Players      []Participant
	LanguageCode dictionary.LanguageCode
}

func NewGameService(
	playerRepo repositories.PlayerRepository,
	gameRepo repositories.GameRepository,
	gameParticipantRepo repositories.GameParticipantRepository,
	botRepository repositories.BotRepository,
) *GameService {
	return &GameService{
		playerRepository:          playerRepo,
		gameRepository:            gameRepo,
		botRepository:             botRepository,
		gameParticipantRepository: gameParticipantRepo,
	}
}

func (s *GameService) PlayerCanCreateGame(playerID int64) (bool, error) {
	games, err := s.gameRepository.FindByCreatorID(playerID)
	if err != nil {
		return false, err
	}
	return len(games) < MaxGamesPerPlayer, nil
}

func (s *GameService) validateParticipants(participants []Participant) error {
	foundParticipants := make(map[string]bool)

	for _, participant := range participants {
		key := fmt.Sprintf("%d_%t", participant.ID, participant.IsBot)
		if foundParticipants[key] {
			return fmt.Errorf("duplicate participant: ID %d, IsBot %t", participant.ID, participant.IsBot)
		}
		foundParticipants[key] = true

		if participant.IsBot {
			if _, err := s.botRepository.FindById(participant.ID); err != nil {
				return err
			}
			continue
		}

		if _, err := s.playerRepository.FindByUserId(participant.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *GameService) NewGame(options NewGameOptions) error {
	// Validate language exists
	_, exists := dictionary.Languages[options.LanguageCode]
	if !exists {
		return fmt.Errorf("invalid language code: %s", options.LanguageCode)
	}

	// Check if the creator can create a new game
	canCreate, err := s.PlayerCanCreateGame(options.CreatorID)
	if err != nil {
		return err
	}

	if !canCreate {
		return fmt.Errorf("player %d has reached the maximum number of games", options.CreatorID)
	}

	// Validate all participants exist
	if err := s.validateParticipants(options.Players); err != nil {
		return err
	}

	game := &models.Game{
		CreatorID:          options.CreatorID,
		CreatedAt:          time.Now(),
		Status:             models.GameStatusWaiting,
		Turn:               0,
		CurrentParticipant: 0,
		Language:           options.LanguageCode,
		Board:              nil,
		TileBag:            []byte{},
	}
	if err = s.gameRepository.Create(game); err != nil {
		return err
	}

	// Create game participants
	for _, participant := range options.Players {
		gameParticipant := &models.GameParticipant{
			GameID:        game.ID,
			ParticipantID: participant.ID,
			IsBot:         participant.IsBot,
		}
		if err := s.gameParticipantRepository.Create(gameParticipant); err != nil {
			return err
		}
	}

	return nil
}
