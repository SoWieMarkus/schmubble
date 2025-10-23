package services

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/server/internal/events"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/internal/repositories"
)

type GameService struct {
	events          events.EventBusInterface
	games           repositories.GameRepository
	users           repositories.UserRepository
	bots            repositories.BotRepository
	processingMoves sync.Map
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
const MinRequiredParticipantsToStart = 2
const MinParticipants = 1
const MaxParticipants = 3

type CreateGameOptionsParticipant struct {
	IsBot bool  `validate:"required" json:"isBot"`
	ID    int64 `validate:"required" json:"id"`
}

type CreateGameOptions struct {
	Participants []CreateGameOptionsParticipant `validate:"required" json:"participants"`
	Language     dictionary.LanguageCode        `validate:"required"`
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
	ErrGameServiceUnknown                         = errors.New("unknown error occurred")
	ErrGameServiceGameNotFound                    = errors.New("game not found")
	ErrGameServiceGameIsNotWaitingForParticipants = errors.New("game is not waiting for participants")
	ErrGameServiceFailedToAnswerInvitation        = errors.New("failed to answer game invitation")
)

func (s *GameService) CreateGame(userID int64, options CreateGameOptions) error {
	lockKey := fmt.Sprintf("create_game_user_%d", userID)
	if _, loaded := s.processingMoves.LoadOrStore(lockKey, true); loaded {
		return fmt.Errorf("another game creation is already in progress for user %d", userID)
	}
	defer s.processingMoves.Delete(lockKey)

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
	if !s.users.UserWithIdExists(userID) {
		return ErrGameServiceCreatorNotFound
	}

	// Check if the user has reached the maximum number of active games that the user created
	activeGamesCount := s.games.GetActiveGamesCountByCreatorId(userID)
	if activeGamesCount >= MaxGamesPerCreator {
		return ErrGameServiceMaxActiveGamesReached
	}

	// Store found participants to prevent duplicates
	foundParticipant := make(map[string]bool)
	// Mark creator as found to prevent duplicates
	creatorKey := fmt.Sprintf("%t-%d", false, userID)
	foundParticipant[creatorKey] = true

	validatedParticipants := []*models.GameParticipant{}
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
		validatedParticipants = append(validatedParticipants, &validatedParticipant)
		index++
	}

	// Create participant for the creator and auto-accept
	validatedParticipants = append(validatedParticipants, &models.GameParticipant{
		ParticipantID: userID,
		IsBot:         false,
		InviteStatus:  models.GameParticipantInviteAccepted,
		TurnOrder:     index,
	})

	game := &models.Game{
		CreatorID: userID,
		Active:    true,
		Started:   false,
		Language:  options.Language,
	}

	if err := s.games.CreateGame(game, validatedParticipants); err != nil {
		return ErrGameServiceUnknown
	}

	slog.Info("created new game", "game_id", game.ID, "creator_id", userID, "participants", len(validatedParticipants))

	gameCreatedEvent := events.GameCreated{GameID: game.ID, CreatorID: userID}
	s.events.Publish(gameCreatedEvent)

	return nil
}

func (s *GameService) ProcessGameStart(gameID int64) {
	slog.Info("checking if game can start", "game_id", gameID)

	participants := s.games.GetParticipantsOfGame(gameID)
	if len(participants) == 0 {
		slog.Error("no participants found for game", "game_id", gameID)
		return
	}

	pendingParticipants := 0
	activeParticipants := 0

	for _, participant := range participants {
		switch participant.InviteStatus {
		case models.GameParticipantInvitePending:
			pendingParticipants++
		case models.GameParticipantInviteAccepted:
			activeParticipants++
		}
	}
	if pendingParticipants > 0 {
		slog.Info("game still has pending participants", "game_id", gameID, "pendingParticipants", pendingParticipants)
		return
	}

	if activeParticipants < MinRequiredParticipantsToStart {
		slog.Info("not enough active participants to start the game. Abandoning game", "game_id", gameID, "activeParticipants", activeParticipants)
		if err := s.games.AbandonGame(gameID); err != nil {
			slog.Error("failed to abandon game", "game_id", gameID, "error", err)
			return
		}
		s.events.Publish(events.GameAbandoned{GameID: gameID})
		return
	}

	slog.Info("starting game", "game_id", gameID)
	// TODO: distribute tiles to participants
	// TODO: set current participant to random number among participants

	if err := s.games.StartGame(gameID); err != nil {
		slog.Error("failed to start game", "game_id", gameID, "error", err)
		return
	}

	s.events.Publish(events.GameStarted{GameID: gameID})
}

func (s *GameService) AnswerGameInvitation(gameID int64, userID int64, accept bool) error {
	game := s.games.GetGameById(gameID)
	if game == nil {
		return ErrGameServiceGameNotFound
	}
	if !game.IsWaitingForParticipants() {
		return ErrGameServiceGameIsNotWaitingForParticipants
	}

	if err := s.games.AnswerGameInvitation(gameID, userID, accept); err != nil {
		return ErrGameServiceFailedToAnswerInvitation
	}

	event := events.GameInvitationAnswered{GameID: gameID, UserID: userID, Accepted: accept}
	s.events.Publish(event)

	return nil
}

func (s *GameService) Forfeit(gameID int64, userID int64) error {
	// TODO: Check if user is part of the game
	// TODO: Mark user as forfeited
	// TODO: Check if the current player forfeited and update current player to next player
	// TODO: Send Player Forfeited event
	// TODO: async Update player statistics if needed
	// TODO: -> Trigger Game End check
	// TODO: -> Trigger Check if next player is a bot, trigger bot move event
	return nil
}

func (s *GameService) ProcessMove() error {
	// TODO: Validate game exists
	// TODO: Validate it's the player's turn
	// TODO: Validate that the player has the tiles they want to play
	// TODO: Validate the move
	// TODO: Validate that the game is in state running
	// TODO: async Apply the move
	// TODO: async Give player new tiles if needed
	// TODO: async Update current player to next player
	// TODO: async Update player statistics if needed
	// TODO: async Send Move Made event
	// TODO: -> Trigger Game End check
	// TODO: -> Trigger Check if next player is a bot, trigger bot move event
	return nil
}

func (s *GameService) CheckGameEnd(gameID int64) error {
	// TODO: async Check if all players have forfeited (only one player left or only bots left)
	// TODO: async Check if tile bag is empty and a player has used all their tiles
	return nil
}

func (s *GameService) GetGameInvitations(userID int64) []models.GameWithCreator {
	return s.games.GetGameInvitations(userID)
}

func (s *GameService) GetGameById(gameID int64) *models.Game {
	return s.games.GetGameById(gameID)
}

func (s *GameService) GetRunningGamesOfUser(userID int64) []models.GameWithParticipantProfiles {
	return s.games.GetRunningGamesOfUser(userID)
}
