package game

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/platform/database"
	"github.com/SoWieMarkus/schmubble/internal/storage/sqlc"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Service implements the game lifecycle use cases: create, join, ready/start
// and read. Applying moves lives in the move domain.
type Service struct {
	pool       *pgxpool.Pool
	notifier   Notifier
	botTrigger BotTrigger
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool, notifier: noopNotifier{}, botTrigger: noopBotTrigger{}}
}

// SetNotifier wires the realtime notification layer. It is called during
// startup wiring after the hub is constructed. Passing nil resets to the no-op
// notifier so the service never has a nil dependency.
func (s *Service) SetNotifier(n Notifier) {
	if n == nil {
		s.notifier = noopNotifier{}
		return
	}
	s.notifier = n
}

// SetBotTrigger wires the bot worker used to schedule bot turns. Passing nil
// resets to a no-op trigger so the service never has a nil dependency.
func (s *Service) SetBotTrigger(t BotTrigger) {
	if t == nil {
		s.botTrigger = noopBotTrigger{}
		return
	}
	s.botTrigger = t
}

// humanRecipients returns the user ids of all non-bot players; bots have no
// user id and receive no realtime events.
func humanRecipients(players []sqlc.GamePlayer) []int64 {
	ids := make([]int64, 0, len(players))
	for _, p := range players {
		if p.UserID != nil {
			ids = append(ids, *p.UserID)
		}
	}
	return ids
}

// Snapshot is a read model of a game returned to the transport layer.
type Snapshot struct {
	Game    sqlc.Game
	Players []sqlc.GamePlayer
	Moves   []sqlc.Move
}

// Create starts a new game in the waiting-for-players state with a freshly
// shuffled bag and adds the creator as the first player.
func (s *Service) Create(ctx context.Context, creatorUserID int64, langCode, boardName string) (*Snapshot, error) {
	lang, err := languages.GetLanguage(language.Code(langCode))
	if err != nil {
		return nil, domain.ErrInvalidInput
	}
	if boardName == "" {
		boardName = "default"
	}
	if _, err := loadBoard(boardName); err != nil {
		return nil, domain.ErrInvalidInput
	}

	seed := time.Now().UnixNano()
	bag, err := tiles.NewBagFromLanguage(lang)
	if err != nil {
		return nil, err
	}
	bag.Shuffle(seed)

	var snapshot *Snapshot
	err = database.RunInTx(ctx, s.pool, func(tx pgx.Tx) error {
		r := NewRepository(tx)
		g, err := r.CreateGame(ctx, sqlc.CreateGameParams{
			State:              string(schmubble.GameStateWaitingForPlayers),
			LanguageCode:       langCode,
			BoardName:          boardName,
			Bag:                bag.Encode(),
			CurrentPlayerIndex: 0,
			Seed:               seed,
		})
		if err != nil {
			return err
		}
		if _, err := r.CreateGamePlayer(ctx, newPlayerParams(g.ID, &creatorUserID, false)); err != nil {
			return err
		}
		snapshot, err = loadSnapshot(ctx, r, g.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return snapshot, nil
}

// Join adds a user as a player to a waiting game.
func (s *Service) Join(ctx context.Context, gameID, userID int64) error {
	if err := database.RunInTx(ctx, s.pool, func(tx pgx.Tx) error {
		r := NewRepository(tx)
		g, err := r.GetGameForUpdate(ctx, gameID)
		if err != nil {
			return err
		}
		if schmubble.GameState(g.State) != schmubble.GameStateWaitingForPlayers {
			return domain.ErrConflict
		}
		_, err = r.CreateGamePlayer(ctx, newPlayerParams(gameID, &userID, false))
		return err
	}); err != nil {
		return err
	}

	// Notify existing participants after commit.
	if snapshot, err := s.Get(ctx, gameID); err == nil {
		s.notifier.Notify(ctx, humanRecipients(snapshot.Players), Event{
			Type:   EventPlayerJoined,
			GameID: gameID,
			UserID: userID,
		})
	}
	return nil
}

// AddBot adds a bot player to a waiting game. Bots are always ready.
func (s *Service) AddBot(ctx context.Context, gameID int64) error {
	return database.RunInTx(ctx, s.pool, func(tx pgx.Tx) error {
		r := NewRepository(tx)
		g, err := r.GetGameForUpdate(ctx, gameID)
		if err != nil {
			return err
		}
		if schmubble.GameState(g.State) != schmubble.GameStateWaitingForPlayers {
			return domain.ErrConflict
		}
		params := newPlayerParams(gameID, nil, true)
		params.Ready = true
		_, err = r.CreateGamePlayer(ctx, params)
		return err
	})
}

// Ready marks a player ready and, once all players are ready, starts the game.
// Starting draws initial racks and assigns turn order via pkg/schmubble.
func (s *Service) Ready(ctx context.Context, gameID, userID int64) (*Snapshot, error) {
	var snapshot *Snapshot
	var started bool
	err := database.RunInTx(ctx, s.pool, func(tx pgx.Tx) error {
		r := NewRepository(tx)
		g, err := r.GetGameForUpdate(ctx, gameID)
		if err != nil {
			return err
		}
		if schmubble.GameState(g.State) != schmubble.GameStateWaitingForPlayers {
			return domain.ErrConflict
		}

		player, err := r.GetGamePlayerByUser(ctx, sqlc.GetGamePlayerByUserParams{
			GameID: gameID,
			UserID: &userID,
		})
		if err != nil {
			return err
		}
		if err := r.SetGamePlayerReady(ctx, sqlc.SetGamePlayerReadyParams{ID: player.ID, Ready: true}); err != nil {
			return err
		}

		// Reload state and try to start.
		players, err := r.ListGamePlayers(ctx, gameID)
		if err != nil {
			return err
		}
		if !allReady(players) {
			snapshot, err = loadSnapshot(ctx, r, gameID)
			return err
		}

		agg, err := toAggregate(g, players, nil)
		if err != nil {
			return err
		}
		if err := agg.Start(); err != nil {
			return err
		}
		if err := persistAggregate(ctx, r, agg); err != nil {
			return err
		}
		started = true
		snapshot, err = loadSnapshot(ctx, r, gameID)
		return err
	})
	if err != nil {
		return nil, err
	}

	if started {
		s.notifier.Notify(ctx, humanRecipients(snapshot.Players), Event{
			Type:   EventGameStarted,
			GameID: gameID,
		})
		// If the first player to move is a bot, kick off its turn.
		if firstPlayer, ok := findPlayerByTurnOrder(snapshot.Players, int(snapshot.Game.CurrentPlayerIndex)); ok && firstPlayer.IsBot {
			s.botTrigger.Schedule(gameID)
		}
	}
	return snapshot, nil
}

// Get returns the current snapshot of a game.
func (s *Service) Get(ctx context.Context, gameID int64) (*Snapshot, error) {
	r := NewRepository(s.pool)
	snapshot, err := loadSnapshot(ctx, r, gameID)
	if err != nil {
		return nil, err
	}
	return snapshot, nil
}

// ListForUser returns all games a user participates in.
func (s *Service) ListForUser(ctx context.Context, userID int64) ([]sqlc.Game, error) {
	return NewRepository(s.pool).ListGamesForUser(ctx, &userID)
}

func newPlayerParams(gameID int64, userID *int64, isBot bool) sqlc.CreateGamePlayerParams {
	return sqlc.CreateGamePlayerParams{
		GameID:    gameID,
		UserID:    userID,
		IsBot:     isBot,
		Rack:      "",
		Ready:     false,
		Active:    true,
		TurnOrder: 0,
		Score:     0,
	}
}

func allReady(players []sqlc.GamePlayer) bool {
	if len(players) < schmubble.MinRequiredPlayers {
		return false
	}
	for _, p := range players {
		if !p.Ready {
			return false
		}
	}
	return true
}

// loadSnapshot loads a game with its players and moves.
func loadSnapshot(ctx context.Context, r Repository, gameID int64) (*Snapshot, error) {
	g, err := r.GetGameByID(ctx, gameID)
	if err != nil {
		return nil, err
	}
	players, err := r.ListGamePlayers(ctx, gameID)
	if err != nil {
		return nil, err
	}
	moves, err := r.ListMoves(ctx, gameID)
	if err != nil {
		return nil, err
	}
	return &Snapshot{Game: g, Players: players, Moves: moves}, nil
}

// persistAggregate writes the mutated game and player state back to storage.
func persistAggregate(ctx context.Context, r Repository, agg *schmubble.Schmubble) error {
	if err := r.UpdateGameState(ctx, sqlc.UpdateGameStateParams{
		ID:                 agg.Game.GetID(),
		Bag:                agg.Game.GetBag().Encode(),
		State:              string(agg.Game.GetState()),
		CurrentPlayerIndex: int32(agg.Game.GetCurrentPlayerIndex()),
	}); err != nil {
		return err
	}

	for _, p := range agg.Players {
		if err := r.UpdateGamePlayer(ctx, sqlc.UpdateGamePlayerParams{
			ID:        p.GetID(),
			Rack:      tiles.Rack(p.GetRack()).Encode(),
			Ready:     p.Ready(),
			Active:    p.IsActive(),
			TurnOrder: int32(p.GetTurnOrder()),
			Score:     int32(p.GetScore()),
		}); err != nil {
			return err
		}
	}
	return nil
}
