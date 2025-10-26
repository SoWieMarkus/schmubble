package services

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/engine"
	"github.com/SoWieMarkus/schmubble/server/internal/errors"
	"github.com/SoWieMarkus/schmubble/server/internal/events"
	schmubble "github.com/SoWieMarkus/schmubble/server/internal/games"
	"github.com/SoWieMarkus/schmubble/server/internal/models"
	"github.com/SoWieMarkus/schmubble/server/internal/repositories"
)

type GameService struct {
	events          events.EventBusInterface
	games           repositories.SchmubbleRepository
	users           repositories.UserRepository
	bots            repositories.BotRepository
	processingMoves sync.Map
}

func NewGameService(
	events events.EventBusInterface,
	games repositories.SchmubbleRepository,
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
	ErrGameServiceCreateGameLock      = errors.NewError(http.StatusConflict, "service.game.create.lock", "another game creation is already in progress for this user")
	ErrGameServiceParticipantNotFound = func(participantId int64, isBot bool) *errors.Error {
		message := fmt.Sprintf("participant with id %d (isBot: %t) does not exist", participantId, isBot)
		err := errors.NewError(http.StatusNotFound, "service.game.participant_not_found", message)
		return &err
	}

	ErrGameServiceNotEnoughParticipants = errors.NewError(http.StatusBadRequest, "service.game.create.not_enough_participants", fmt.Sprintf("a minimum of %d participants is required to create a game", MinParticipants))
	ErrGameServiceTooManyParticipants   = errors.NewError(http.StatusBadRequest, "service.game.create.too_many_participants", fmt.Sprintf("a maximum of %d participants is allowed (excluding the creator)", MaxParticipants))
	ErrGameServiceMaxActiveGamesReached = errors.NewError(http.StatusConflict, "service.game.create.max_active_games_reached", "user has reached the maximum number of active games they can create")
	ErrGameServiceInvalidLanguageCode   = errors.NewError(http.StatusBadRequest, "service.game.create.invalid_language_code", "invalid language code")
	ErrGameServiceDuplicateParticipant  = func(participantId int64, isBot bool) *errors.Error {
		message := fmt.Sprintf("duplicate participant with id %d (isBot: %t) found", participantId, isBot)
		err := errors.NewError(http.StatusBadRequest, "service.game.create.duplicate_participant", message)
		return &err
	}
	ErrGameServiceInvalidMove = errors.NewError(http.StatusBadRequest, "service.game.invalid_move", "the provided move is invalid")
	ErrGameNotFound           = errors.NewError(http.StatusNotFound, "service.game.not_found", "game not found")
)

func (s *GameService) validateParticipants(userID int64, options CreateGameOptions) ([]models.SchmubbleParticipant, error) {
	// Store found participants to prevent duplicates
	foundParticipant := make(map[string]bool)
	// Mark creator as found to prevent duplicates
	creatorKey := fmt.Sprintf("%t-%d", false, userID)
	foundParticipant[creatorKey] = true

	validatedParticipants := []models.SchmubbleParticipant{}
	// Validate all participants exist
	index := 1
	for _, participant := range options.Participants {
		var inviteStatus models.SchmubbleParticipantInviteStatus

		// If participant is a bot, check if it exists
		if participant.IsBot {
			bot, err := s.bots.GetBotById(participant.ID)
			if err != nil {
				return nil, fmt.Errorf("failed to get bot by id %d: %w", participant.ID, err)
			}
			if bot == nil {
				return nil, ErrGameServiceParticipantNotFound(participant.ID, participant.IsBot)
			}
			inviteStatus = models.SchmubbleParticipantInviteAccepted
		}

		// If participant is a user, check if they exist
		if !participant.IsBot {
			user, err := s.users.GetUserById(participant.ID)
			if err != nil {
				return nil, fmt.Errorf("failed to get user by id %d: %w", participant.ID, err)
			}
			if user == nil {
				return nil, ErrGameServiceParticipantNotFound(participant.ID, participant.IsBot)
			}
			inviteStatus = models.SchmubbleParticipantInvitePending
		}

		// Check if a participant does already exists
		key := fmt.Sprintf("%t-%d", participant.IsBot, participant.ID)
		if _, exists := foundParticipant[key]; exists {
			return nil, ErrGameServiceDuplicateParticipant(participant.ID, participant.IsBot)
		}
		foundParticipant[key] = true

		// Participant is valid, add to list
		validatedParticipant := models.SchmubbleParticipant{
			ParticipantID: participant.ID,
			IsBot:         participant.IsBot,
			InviteStatus:  inviteStatus,
			TurnOrder:     index,
		}
		validatedParticipants = append(validatedParticipants, validatedParticipant)
		index++
	}

	// Create participant for the creator and auto-accept
	validatedParticipants = append(validatedParticipants, models.SchmubbleParticipant{
		ParticipantID: userID,
		IsBot:         false,
		InviteStatus:  models.SchmubbleParticipantInviteAccepted,
		TurnOrder:     index,
	})
	return validatedParticipants, nil
}

func (s *GameService) CreateGame(userID int64, options CreateGameOptions) error {
	lockKey := fmt.Sprintf("create_game_user_%d", userID)
	if _, loaded := s.processingMoves.LoadOrStore(lockKey, true); loaded {
		return &ErrGameServiceCreateGameLock
	}
	defer s.processingMoves.Delete(lockKey)

	if len(options.Participants) < MinParticipants {
		return &ErrGameServiceNotEnoughParticipants
	}

	if len(options.Participants) > MaxParticipants {
		return &ErrGameServiceTooManyParticipants
	}
	if _, ok := dictionary.Languages[options.Language]; !ok {
		return &ErrGameServiceInvalidLanguageCode
	}

	// Check if the user has reached the maximum number of active games that the user created
	activeGamesCount, err := s.games.GetActiveGamesCountByCreatorId(userID)
	if err != nil {
		return err
	}
	if activeGamesCount >= MaxGamesPerCreator {
		return &ErrGameServiceMaxActiveGamesReached
	}

	language := dictionary.Languages[options.Language]
	schmubbleBag := language.GetBag()

	game := &models.SchmubbleGame{
		CreatorID: userID,
		Active:    true,
		Started:   false,
		Language:  options.Language,
		Bag:       schmubbleBag.Encode(),
	}

	validatedParticipants, err := s.validateParticipants(userID, options)
	if err != nil {
		return err
	}

	if err := s.games.Create(game, validatedParticipants); err != nil {
		return err
	}
	slog.Info("created new game", "game_id", game.ID, "creator_id", userID, "participants", len(validatedParticipants))

	gameCreatedEvent := events.GameCreated{GameID: game.ID, CreatorID: userID}
	s.events.Publish(gameCreatedEvent)

	schmubble := s.games.Load(game.ID)

	// Try to start the game immediately after creating (e.g. if only bots are invited)
	// If it can't start the request was still valid, but we return early
	if err := s.startGameIfPossible(schmubble); err != nil {
		return nil
	}

	return nil
}

func (s *GameService) AnswerGameInvitation(gameID int64, userID int64, accept bool) error {
	game := s.games.Load(gameID)
	if game == nil {
		return &ErrGameNotFound
	}
	if err := game.AnswerGameInvitation(userID, false, accept); err != nil {
		return err
	}

	s.games.Save(game)

	event := events.GameInvitationAnswered{GameID: gameID, UserID: userID, Accepted: accept}
	s.events.Publish(event)

	// Try to start the game if possible
	if err := s.startGameIfPossible(game); err != nil {
		return nil
	}
	return nil
}

func (s *GameService) Forfeit(gameID int64, userID int64) error {
	game := s.games.Load(gameID)
	if game == nil {
		return &ErrGameNotFound
	}
	if err := game.Forfeit(userID, false); err != nil {
		return &ErrGameServiceInvalidMove
	}
	s.games.Save(game)

	if err := s.postProcessMove(game); err != nil {
		return err
	}

	return nil
}

func (s *GameService) Pass(gameID int64, userID int64) error {
	game := s.games.Load(gameID)
	if game == nil {
		return &ErrGameNotFound
	}
	if err := game.Pass(userID, false); err != nil {
		return &ErrGameServiceInvalidMove
	}

	s.games.Save(game)

	if err := s.postProcessMove(game); err != nil {
		return err
	}

	return nil
}

func (s *GameService) Play(gameID int64, userID int64, placements []board.TilePlacement) error {
	game := s.games.Load(gameID)
	if game == nil {
		return &ErrGameNotFound
	}
	result, err := game.Play(userID, false, placements)
	if err != nil {
		return err
	}
	if !result.Valid {
		return &ErrGameServiceInvalidMove
	}

	s.games.Save(game)
	return nil
}

func (s *GameService) ExchangeTiles(gameID int64, userID int64, tiles []board.Tile) error {
	game := s.games.Load(gameID)
	if game == nil {
		return &ErrGameNotFound
	}
	if err := game.ExchangeTiles(userID, false, tiles); err != nil {
		return &ErrGameServiceInvalidMove
	}

	s.games.Save(game)

	if err := s.postProcessMove(game); err != nil {
		return err
	}

	return nil
}

func (s *GameService) ValidateTurn(gameID int64, placements []board.TilePlacement) (*engine.Result, error) {
	game := s.games.Load(gameID)
	if game == nil {
		return nil, &ErrGameNotFound
	}
	return game.ValidateTurn(placements), nil
}

// Check if the game can be started, and start it if possible
func (s *GameService) startGameIfPossible(game *schmubble.Schmubble) error {
	if game == nil || game.Game == nil {
		return fmt.Errorf("invalid game provided")
	}

	// TODO: check if game was abandoned
	if err := game.Start(); err != nil {
		return err
	}
	s.games.Save(game)

	gameStartedEvent := events.GameStarted{GameID: game.Game.ID}
	s.events.Publish(gameStartedEvent)

	// If the game was started successfully, we can initiate the first turn with this
	if err := s.postProcessMove(game); err != nil {
		return err
	}

	return nil
}

func (s *GameService) postProcessMove(game *schmubble.Schmubble) error {
	if game == nil || game.Game == nil {
		return fmt.Errorf("invalid game provided")
	}

	// TODO: Check if game is over

	// First call next to give the current player new tiles
	if err := game.Next(); err != nil {
		return err
	}

	if err := game.Finish(); err == nil {
		s.games.Save(game)

		// TODO: Publish game over event
		return nil
	}

	s.games.Save(game)

	currentParticipant := game.GetCurrentParticipant()
	if currentParticipant == nil {
		return fmt.Errorf("failed to get current participant after move")
	}

	nextPlayerEvent := events.GameNextPlayer{
		GameID:       game.Game.ID,
		NextPlayerID: currentParticipant.ParticipantID,
		IsBot:        currentParticipant.IsBot,
	}
	s.events.Publish(nextPlayerEvent)
	return nil
}

func (s *GameService) GetGameInvitationsByUserID(userID int64) ([]models.SchmubbleGameWithCreator, error) {
	invites, err := s.games.GetGameInvitationsByUserID(userID)
	if err != nil {
		return nil, err
	}

	userIDs := make([]int64, 0, len(invites))
	for _, invite := range invites {
		userIDs = append(userIDs, invite.CreatorID)
	}

	creators, err := s.users.GetUserProfilesByUserIDs(userIDs)
	if err != nil {
		return nil, err
	}

	var result []models.SchmubbleGameWithCreator
	for _, invite := range invites {
		var creatorOfGame models.UserProfile
		if creator, exists := creators[invite.CreatorID]; exists && creator != nil {
			creatorOfGame = *creator
		}

		result = append(result, models.SchmubbleGameWithCreator{
			SchmubbleGame: invite,
			Creator:       creatorOfGame,
		})
	}

	return result, nil
}
