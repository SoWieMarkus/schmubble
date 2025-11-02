package schmubble

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync"

	"github.com/SoWieMarkus/schmubble/core/board"
	"github.com/SoWieMarkus/schmubble/core/dictionary"
	"github.com/SoWieMarkus/schmubble/core/schmubble"
	"github.com/SoWieMarkus/schmubble/core/tiles"
	authRepository "github.com/SoWieMarkus/schmubble/server/internal/domains/authentication/repository"
	botRepository "github.com/SoWieMarkus/schmubble/server/internal/domains/bot/repository"
	schmubbleEvents "github.com/SoWieMarkus/schmubble/server/internal/domains/schmubble/events"
	"github.com/SoWieMarkus/schmubble/server/internal/domains/schmubble/models"
	schmubbleRepository "github.com/SoWieMarkus/schmubble/server/internal/domains/schmubble/repository"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/errors"
	"github.com/SoWieMarkus/schmubble/server/internal/shared/events"
)

type Service struct {
	events          events.Events
	games           schmubbleRepository.Repository
	authentication  authRepository.Repository
	bots            botRepository.Repository
	languages       dictionary.LanguageRepository
	processingMoves sync.Map
}

func NewService(
	events events.Events,
	games schmubbleRepository.Repository,
	authentication authRepository.Repository,
	bots botRepository.Repository,
	languages dictionary.LanguageRepository,
) *Service {
	return &Service{events: events,
		games:          games,
		authentication: authentication,
		bots:           bots,
		languages:      languages,
	}
}

const MaxGamesPerCreator = 10
const MinRequiredPlayersToStart = 2
const MinPlayers = 1
const MaxPlayers = 3

type CreateGameOptions struct {
	Players []struct {
		IsBot bool  `validate:"required" json:"isBot"`
		ID    int64 `validate:"required" json:"id"`
	} `validate:"required" json:"players"`
	Language dictionary.LanguageCode `validate:"required"`
}

var (
	ErrGameInvitationAlreadyAnswered = errors.NewError(http.StatusBadRequest, "service.schmubble.invitation.already_answered", "game invitation has already been answered")
	ErrServiceCreateGameLock         = errors.NewError(http.StatusConflict, "service.schmubble.create.lock", "another game creation is already in progress for this user")
	ErrServicePlayerNotFound         = func(playerId int64, isBot bool) *errors.Error {
		message := fmt.Sprintf("player with id %d (isBot: %t) does not exist", playerId, isBot)
		err := errors.NewError(http.StatusNotFound, "service.schmubble.player_not_found", message)
		return &err
	}

	ErrServiceNotEnoughPlayers      = errors.NewError(http.StatusBadRequest, "service.schmubble.create.not_enough_players", fmt.Sprintf("a minimum of %d players is required to create a game", MinPlayers))
	ErrServiceTooManyPlayers        = errors.NewError(http.StatusBadRequest, "service.schmubble.create.too_many_players", fmt.Sprintf("a maximum of %d players is allowed (excluding the creator)", MaxPlayers))
	ErrServiceMaxActiveGamesReached = errors.NewError(http.StatusConflict, "service.schmubble.create.max_active_games_reached", "user has reached the maximum number of active games they can create")
	ErrServiceInvalidLanguageCode   = errors.NewError(http.StatusBadRequest, "service.schmubble.create.invalid_language_code", "invalid language code")
	ErrServiceDuplicatePlayer       = func(playerId int64, isBot bool) *errors.Error {
		message := fmt.Sprintf("duplicate player with id %d (isBot: %t) found", playerId, isBot)
		err := errors.NewError(http.StatusBadRequest, "service.schmubble.create.duplicate_player", message)
		return &err
	}

	ErrGameNotFound          = errors.NewError(http.StatusNotFound, "service.schmubble.not_found", "game not found")
	ErrGameFailedToApplyMove = func(err error) *errors.Error {
		message := fmt.Sprintf("failed to apply move to the game state: %v", err)
		e := errors.NewError(http.StatusInternalServerError, "service.schmubble.failed_to_apply_move", message)
		return &e
	}
	ErrServiceInvalidMove = func(err error) *errors.Error {
		message := fmt.Sprintf("invalid move: %v", err)
		e := errors.NewError(http.StatusBadRequest, "service.schmubble.invalid_move", message)
		return &e
	}
)

func (s *Service) validatePlayers(userID int64, options CreateGameOptions) ([]models.Player, error) {
	// Store found players to prevent duplicates
	foundPlayer := make(map[string]bool)
	// Mark creator as found to prevent duplicates
	creatorKey := fmt.Sprintf("%t-%d", false, userID)
	foundPlayer[creatorKey] = true

	validatedPlayers := []models.Player{}
	// Validate all players exist
	for _, player := range options.Players {
		var inviteStatus models.PlayerInviteStatus

		// If player is a bot, check if it exists
		if player.IsBot {
			bot, err := s.bots.GetBotById(player.ID)
			if err != nil {
				return nil, fmt.Errorf("failed to get bot by id %d: %w", player.ID, err)
			}
			if bot == nil {
				return nil, ErrServicePlayerNotFound(player.ID, player.IsBot)
			}
			inviteStatus = models.PlayerInviteAccepted
		}

		// If player is a user, check if they exist
		if !player.IsBot {
			user, err := s.authentication.GetUserById(player.ID)
			if err != nil {
				return nil, fmt.Errorf("failed to get user by id %d: %w", player.ID, err)
			}
			if user == nil {
				return nil, ErrServicePlayerNotFound(player.ID, player.IsBot)
			}
			inviteStatus = models.PlayerInvitePending
		}

		// Check if a player does already exists
		key := fmt.Sprintf("%t-%d", player.IsBot, player.ID)
		if _, exists := foundPlayer[key]; exists {
			return nil, ErrServiceDuplicatePlayer(player.ID, player.IsBot)
		}
		foundPlayer[key] = true

		// Player is valid, add to list
		validatedPlayer := models.Player{
			PlayerID:     player.ID,
			Bot:          player.IsBot,
			InviteStatus: inviteStatus,
		}
		validatedPlayers = append(validatedPlayers, validatedPlayer)
	}

	// Create player for the creator and auto-accept
	validatedPlayers = append(validatedPlayers, models.Player{
		PlayerID:     userID,
		Bot:          false,
		InviteStatus: models.PlayerInviteAccepted,
	})
	return validatedPlayers, nil
}

func (s *Service) CreateGame(userID int64, options CreateGameOptions) error {
	lockKey := fmt.Sprintf("create_game_user_%d", userID)
	if _, loaded := s.processingMoves.LoadOrStore(lockKey, true); loaded {
		return &ErrServiceCreateGameLock
	}
	defer s.processingMoves.Delete(lockKey)

	if len(options.Players) < MinPlayers {
		return &ErrServiceNotEnoughPlayers
	}

	if len(options.Players) > MaxPlayers {
		return &ErrServiceTooManyPlayers
	}

	language, err := s.languages.GetLanguage(options.Language)
	if err != nil {
		return &ErrServiceInvalidLanguageCode
	}

	// Check if the user has reached the maximum number of active games that the user created
	activeGamesCount, err := s.games.GetActiveGamesCountByCreatorId(userID)
	if err != nil {
		return err
	}
	if activeGamesCount >= MaxGamesPerCreator {
		return &ErrServiceMaxActiveGamesReached
	}

	schmubbleBag, err := tiles.NewBagFromLanguage(language)
	if err != nil {
		return err
	}

	game := models.Game{
		CreatorID: userID,
		Active:    true,
		Started:   false,
		Language:  options.Language,
		Bag:       schmubbleBag.Encode(),
	}

	validatedPlayers, err := s.validatePlayers(userID, options)
	if err != nil {
		return err
	}

	if err := s.games.Create(game, validatedPlayers); err != nil {
		return err
	}
	slog.Info("created new game", "game_id", game.ID, "creator_id", userID, "players", len(validatedPlayers))

	gameCreatedEvent := schmubbleEvents.SchmubbleCreated{GameID: game.ID, CreatorID: userID}
	s.events.Publish(gameCreatedEvent)

	schmubble, err := s.load(game.ID)
	if err != nil {
		return err
	}
	if schmubble == nil {
		return fmt.Errorf("failed to load newly created game with id %d", game.ID)
	}

	// Try to start the game immediately after creating (e.g. if only bots are invited)
	// If it can't start the request was still valid, but we return early
	if err := s.startGameIfPossible(schmubble); err != nil {
		return nil
	}

	return nil
}

func (s *Service) AnswerGameInvitation(gameID int64, userID int64, accept bool) error {
	player, err := s.games.GetGamePlayerByGameIDAndPlayerID(gameID, userID, false)
	if err != nil {
		return err
	}
	if player == nil {
		return ErrServicePlayerNotFound(userID, false)
	}

	if player.InviteStatus != models.PlayerInvitePending {
		return &ErrGameInvitationAlreadyAnswered
	}

	// TODO: Update invite status in DB

	event := schmubbleEvents.SchmubbleInvitationAnswered{GameID: gameID, UserID: userID, Accepted: accept}
	s.events.Publish(event)

	schmubble, err := s.load(gameID)
	if err != nil {
		return err
	}

	// Try to start the game if possible
	if err := s.startGameIfPossible(schmubble); err != nil {
		return nil
	}
	return nil
}

func (s *Service) Forfeit(gameID int64, userID int64) error {
	move := &models.Move{
		GameID:   gameID,
		Type:     schmubble.MoveTypeForfeit,
		PlayerID: userID,
		Bot:      false,
		// TODO add missing fields
	}

	if err := s.processMove(gameID, userID, false, move); err != nil {
		return err
	}

	return nil
}

func (s *Service) Pass(gameID int64, userID int64) error {
	move := &models.Move{
		GameID:   gameID,
		Type:     schmubble.MoveTypePass,
		PlayerID: userID,
		Bot:      false,
		// TODO: add missing fields
	}

	if err := s.processMove(gameID, userID, false, move); err != nil {
		return err
	}

	return nil
}

func (s *Service) PlaceTiles(gameID int64, userID int64, placements []board.TilePlacement) error {
	move := &models.Move{
		GameID:   gameID,
		Type:     schmubble.MoveTypePlace,
		Data:     board.EncodeTilePlacements(placements),
		PlayerID: userID,
		Bot:      false,
		// TODO add missing fields
	}
	if err := s.processMove(gameID, userID, false, move); err != nil {
		return err
	}

	return nil
}

func (s *Service) ExchangeTiles(gameID int64, userID int64, tilesToExchange []tiles.Tile) error {
	move := &models.Move{
		GameID:   gameID,
		Type:     schmubble.MoveTypeExchange,
		Data:     tiles.EncodeTiles(tilesToExchange),
		PlayerID: userID,
		Bot:      false,
		// TODO add missing fields
	}
	if err := s.processMove(gameID, userID, false, move); err != nil {
		return err
	}

	return nil
}

func (s *Service) ValidateTurn(gameID int64, placements []board.TilePlacement) (*board.Result, error) {
	game, err := s.load(gameID)
	if err != nil {
		return nil, err
	}
	if game == nil {
		return nil, &ErrGameNotFound
	}
	result, err := game.Validate(placements)
	if err != nil {
		return nil, ErrServiceInvalidMove(err)
	}

	return result, nil
}

// Check if the game can be started, and start it if possible
func (s *Service) startGameIfPossible(schmubble *schmubble.Schmubble) error {
	// TODO: check if game was abandoned
	if err := schmubble.Start(); err != nil {
		return err
	}
	if err := s.games.Save(schmubble); err != nil {
		return err
	}

	gameStartedEvent := schmubbleEvents.SchmubbleStarted{GameID: schmubble.GetID()}
	s.events.Publish(gameStartedEvent)

	// If the game was started successfully, we can initiate the first turn with this
	if err := s.postProcessMove(schmubble); err != nil {
		return err
	}

	return nil
}

func (s *Service) processMove(gameID int64, userID int64, isBot bool, move schmubble.Move) error {
	schmubble, err := s.load(gameID)
	if err != nil {
		return err
	}
	if schmubble == nil {
		return &ErrGameNotFound
	}

	if err := schmubble.ApplyMove(userID, isBot, move); err != nil {
		return ErrGameFailedToApplyMove(err)
	}

	if err := s.games.Save(schmubble); err != nil {
		return err
	}

	if err := s.postProcessMove(schmubble); err != nil {
		return err
	}

	return nil
}

func (s *Service) postProcessMove(schmubble *schmubble.Schmubble) error {
	if schmubble == nil || schmubble.Game == nil {
		return fmt.Errorf("invalid game provided")
	}

	if err := schmubble.Finish(); err == nil {
		if err := s.games.Save(schmubble); err != nil {
			return err
		}
		// TODO: Publish game over event
		return nil
	}

	if err := s.games.Save(schmubble); err != nil {
		return err
	}

	currentPlayer := schmubble.GetCurrentPlayer()
	if currentPlayer == nil {
		return fmt.Errorf("failed to get current player after move")
	}

	nextPlayerEvent := schmubbleEvents.SchmubbleNextPlayer{
		GameID:       schmubble.GetID(),
		NextPlayerID: currentPlayer.GetID(),
		IsBot:        currentPlayer.IsBot(),
	}
	s.events.Publish(nextPlayerEvent)
	return nil
}

func (s *Service) load(gameID int64) (*schmubble.Schmubble, error) {
	schmubbleGame, err := s.games.GetGameById(gameID)
	if err != nil {
		return nil, err
	}
	if schmubbleGame == nil {
		return nil, &ErrGameNotFound
	}

	schmubblePlayers, err := s.games.GetGamePlayersByGameID(gameID)
	if err != nil {
		return nil, err
	}
	if len(schmubblePlayers) == 0 {
		return nil, fmt.Errorf("no players found for game with id %d", gameID)
	}
	players := make([]schmubble.Player, len(schmubblePlayers))
	for i, p := range schmubblePlayers {
		players[i] = &p
	}

	schmubbleMoves, err := s.games.GetGameMovesByGameID(gameID)
	if err != nil {
		return nil, err
	}
	language, err := s.languages.GetLanguage(schmubbleGame.Language)
	if err != nil {
		return nil, err
	}
	moves := make([]schmubble.Move, len(schmubbleMoves))
	for i, m := range schmubbleMoves {
		moves[i] = &m
	}

	schmubble := schmubble.NewSchmubbleGame(schmubbleGame, players, moves, language)

	return schmubble, nil
}
