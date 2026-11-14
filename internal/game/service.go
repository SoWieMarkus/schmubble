// Package game runs asynchronous games: creating them with invitations,
// starting them once everybody answered, the moves of humans and bots and
// the views the website shows. The rules themselves live in pkg/schmubble,
// this package loads and stores the state around them.
package game

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/schmubble"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// MaxPlayers is the largest number of seats in a game.
const MaxPlayers = 4

// Event kinds pushed to the players of a game.
const (
	EventInvited   = "invited"
	EventUpdated   = "updated"
	EventStarted   = "started"
	EventMove      = "move"
	EventFinished  = "finished"
	EventAbandoned = "abandoned"
)

// Event tells players that a game changed.
type Event struct {
	Kind    string
	GameID  int64
	Version int64
	// Player who caused the change, zero for system changes.
	ActorPlayerID int64
}

// Notifier pushes game events to users.
type Notifier interface {
	GameEvent(userIDs []int64, e Event)
}

// BotScheduler is told about games in which a bot is on turn.
type BotScheduler interface {
	Schedule(gameID int64)
}

// FriendChecker tells whether two users are friends.
type FriendChecker interface {
	AreFriends(ctx context.Context, a, b int64) (bool, error)
}

// Opponent is a seat the creator of a game fills: a friend or a bot.
type Opponent struct {
	UserID int64
	// Id of a bot of the roster (assets/bots).
	Bot string
}

// TileInput identifies a tile on the rack.
type TileInput struct {
	Letter  string
	IsJoker bool
}

// MoveInput is a move a player makes.
type MoveInput struct {
	Type       schmubble.MoveType
	Placements []PlacementInput
	Exchange   []TileInput
}

// Preview is the result of checking a placement without playing it.
type Preview struct {
	Valid bool
	Score int
	Words []Word
	// Set when Valid is false.
	Error *domain.InvalidMove
}

type Service struct {
	repo     *repository
	friends  FriendChecker
	metrics  *metrics.Metrics
	notifier Notifier
	bots     BotScheduler
	now      func() time.Time
	seed     func() int64
}

func NewService(st *store.Store, friends FriendChecker, m *metrics.Metrics) *Service {
	return &Service{
		repo:     newRepository(st),
		friends:  friends,
		metrics:  m,
		notifier: silent{},
		bots:     noBots{},
		now:      func() time.Time { return time.Now().UTC() },
		seed:     cryptoSeed,
	}
}

// SetNotifier connects the service to live push notifications.
func (s *Service) SetNotifier(n Notifier) { s.notifier = n }

// SetBotScheduler connects the service to the bot worker.
func (s *Service) SetBotScheduler(b BotScheduler) { s.bots = b }

// Create starts a new game on the board preset boardName, the default one
// when it is empty. Bots join right away, friends are invited. A game with
// bots only starts immediately.
func (s *Service) Create(ctx context.Context, creatorID int64, code, boardName string, opponents []Opponent) (int64, error) {
	lang, err := languages.GetLanguage(language.Code(code))
	if err != nil {
		return 0, domain.ErrLanguageNotFound
	}
	if boardName == "" {
		boardName = board.DefaultPreset
	}
	layout, err := board.Preset(boardName)
	if err != nil {
		return 0, domain.Invalid("unknown_board", "this board does not exist")
	}
	if len(opponents) == 0 {
		return 0, domain.ErrNotEnoughPlayers
	}
	if len(opponents)+1 > MaxPlayers {
		return 0, domain.ErrTooManyPlayers
	}
	seats := []newPlayer{{userID: &creatorID, accepted: true}}
	seen := map[int64]bool{creatorID: true}
	seenBots := map[string]bool{}
	invited := []int64{}
	for _, o := range opponents {
		if o.UserID == 0 {
			b, ok := bots.Get(o.Bot)
			if !ok {
				return 0, domain.Invalid("unknown_bot", "this bot does not exist")
			}
			if !b.AvailableAt(s.now()) {
				return 0, domain.Invalid("bot_unavailable", "this bot can not be invited at the moment")
			}
			if seenBots[b.ID] {
				return 0, domain.ErrDuplicatePlayer
			}
			seenBots[b.ID] = true
			level, id := BotLevel(b.Level), b.ID
			seats = append(seats, newPlayer{botLevel: &level, botID: &id, accepted: true})
			continue
		}
		if seen[o.UserID] {
			return 0, domain.ErrDuplicatePlayer
		}
		seen[o.UserID] = true
		ok, err := s.friends.AreFriends(ctx, creatorID, o.UserID)
		if err != nil {
			return 0, err
		}
		if !ok {
			return 0, domain.ErrInviteNotFriend
		}
		id := o.UserID
		seats = append(seats, newPlayer{userID: &id})
		invited = append(invited, id)
	}
	var st *state
	now := s.now()
	err = s.repo.inTx(ctx, func(q *store.Queries) error {
		id, err := s.repo.create(ctx, q, lang.Code, layout.Encode(), creatorID, seats, now)
		if err != nil {
			return err
		}
		if st, err = s.repo.load(ctx, q, id); err != nil {
			return err
		}
		if len(invited) > 0 {
			return nil
		}
		if err := s.start(st, now); err != nil {
			return err
		}
		return s.repo.save(ctx, q, st, now)
	})
	if err != nil {
		return 0, err
	}
	s.metrics.GameCreated()
	if len(invited) > 0 {
		s.notifier.GameEvent(invited, Event{Kind: EventInvited, GameID: st.game.ID, Version: st.game.Version, ActorPlayerID: st.players[0].row.ID})
	}
	s.afterChange(st)
	return st.game.ID, nil
}

// Accept accepts the invitation of userID.
func (s *Service) Accept(ctx context.Context, userID, gameID int64) error {
	return s.answer(ctx, userID, gameID, true)
}

// Decline declines the invitation of userID.
func (s *Service) Decline(ctx context.Context, userID, gameID int64) error {
	return s.answer(ctx, userID, gameID, false)
}

func (s *Service) answer(ctx context.Context, userID, gameID int64, accept bool) error {
	return s.change(ctx, gameID, func(st *state, now time.Time) (Event, error) {
		p := st.playerByUser(userID)
		if p == nil {
			return Event{}, domain.ErrNotAPlayer
		}
		if st.game.State != string(schmubble.GameStateWaitingForPlayers) {
			return Event{}, domain.ErrGameNotWaiting
		}
		if p.row.InviteStatus != invitePending {
			return Event{}, domain.ErrInviteNotPending
		}
		if accept {
			p.row.InviteStatus = inviteAccepted
		} else {
			p.row.InviteStatus = inviteDeclined
			p.row.Active = 0
		}
		if err := s.startWhenReady(st, now); err != nil {
			return Event{}, err
		}
		return Event{Kind: EventUpdated, ActorPlayerID: p.row.ID}, nil
	})
}

// Cancel abandons a game that has not started yet. Only its creator can.
func (s *Service) Cancel(ctx context.Context, userID, gameID int64) error {
	return s.change(ctx, gameID, func(st *state, now time.Time) (Event, error) {
		p := st.playerByUser(userID)
		if p == nil {
			return Event{}, domain.ErrNotAPlayer
		}
		if st.game.CreatedBy == nil || *st.game.CreatedBy != userID {
			return Event{}, domain.ErrOnlyCreatorCanCancel
		}
		if st.game.State != string(schmubble.GameStateWaitingForPlayers) {
			return Event{}, domain.ErrGameNotWaiting
		}
		st.game.State = string(schmubble.GameStateAbandoned)
		st.game.FinishedAt = &now
		return Event{ActorPlayerID: p.row.ID}, nil
	})
}

// Play makes a move for userID.
func (s *Service) Play(ctx context.Context, userID, gameID int64, input MoveInput) error {
	return s.change(ctx, gameID, func(st *state, now time.Time) (Event, error) {
		p := st.playerByUser(userID)
		if p == nil {
			return Event{}, domain.ErrNotAPlayer
		}
		if err := s.apply(st, p, input, now); err != nil {
			return Event{}, err
		}
		return Event{Kind: EventMove, ActorPlayerID: p.row.ID}, nil
	})
}

// Preview checks and scores a placement of userID without playing it.
func (s *Service) Preview(ctx context.Context, userID, gameID int64, input []PlacementInput) (Preview, error) {
	st, err := s.repo.load(ctx, s.repo.st.Queries, gameID)
	if err != nil {
		return Preview{}, err
	}
	p := st.playerByUser(userID)
	if p == nil {
		return Preview{}, domain.ErrNotAPlayer
	}
	if st.game.State != string(schmubble.GameStateInProgress) {
		return Preview{}, domain.ErrGameNotInProgress
	}
	_, result, err := st.evaluate(p, input)
	var invalid *domain.InvalidMove
	if errors.As(err, &invalid) {
		return Preview{Valid: false, Words: []Word{}, Error: invalid}, nil
	}
	if err != nil {
		return Preview{}, err
	}
	return Preview{Valid: true, Score: result.Score, Words: wordsOf(result)}, nil
}

// View loads a game as seen by userID.
func (s *Service) View(ctx context.Context, userID, gameID int64) (*View, error) {
	st, err := s.repo.load(ctx, s.repo.st.Queries, gameID)
	if err != nil {
		return nil, err
	}
	p := st.playerByUser(userID)
	if p == nil {
		return nil, domain.ErrNotAPlayer
	}
	return &View{st: st, me: p}, nil
}

// Filter selects games for List.
type Filter string

const (
	FilterActive   Filter = "active"
	FilterFinished Filter = "finished"
)

// List returns the latest 100 games of userID, most recently changed first.
func (s *Service) List(ctx context.Context, userID int64, filter Filter) ([]*View, error) {
	states := []string{string(schmubble.GameStateWaitingForPlayers), string(schmubble.GameStateInProgress)}
	if filter == FilterFinished {
		states = []string{string(schmubble.GameStateCompleted), string(schmubble.GameStateAbandoned)}
	}
	games, err := s.repo.summaries(ctx, userID, states)
	if err != nil {
		return nil, err
	}
	views := make([]*View, 0, len(games))
	for _, st := range games {
		views = append(views, &View{st: st, me: st.playerByUser(userID)})
	}
	return views, nil
}

// LeaveAll takes a user out of every running game before the account is
// deleted: invitations are declined, own waiting games cancelled and running
// games forfeited.
func (s *Service) LeaveAll(ctx context.Context, userID int64) error {
	ids, err := s.repo.activeGameIDs(ctx, userID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		err := s.change(ctx, id, func(st *state, now time.Time) (Event, error) {
			p := st.playerByUser(userID)
			if p == nil {
				return Event{}, domain.ErrNotAPlayer
			}
			switch st.game.State {
			case string(schmubble.GameStateWaitingForPlayers):
				if st.game.CreatedBy != nil && *st.game.CreatedBy == userID {
					st.game.State = string(schmubble.GameStateAbandoned)
					st.game.FinishedAt = &now
				} else {
					p.row.InviteStatus = inviteDeclined
					p.row.Active = 0
					if err := s.startWhenReady(st, now); err != nil {
						return Event{}, err
					}
				}
				return Event{Kind: EventUpdated, ActorPlayerID: p.row.ID}, nil
			default:
				if err := s.apply(st, p, MoveInput{Type: schmubble.MoveTypeForfeit}, now); err != nil {
					return Event{}, err
				}
				return Event{Kind: EventMove, ActorPlayerID: p.row.ID}, nil
			}
		})
		if err != nil {
			return fmt.Errorf("leave game %d: %w", id, err)
		}
	}
	return nil
}

// ResumeBots schedules every game in which a bot is on turn, used on start.
func (s *Service) ResumeBots(ctx context.Context) error {
	ids, err := s.repo.gamesWaitingForBot(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		s.bots.Schedule(id)
	}
	return nil
}

// change loads a game in a transaction, applies fn, saves the result and
// tells everybody about it afterwards. fn returns the event to send, an
// empty kind is replaced by the kind the new game state implies.
func (s *Service) change(ctx context.Context, gameID int64, fn func(st *state, now time.Time) (Event, error)) error {
	var st *state
	var event Event
	stateBefore := ""
	now := s.now()
	err := s.repo.inTx(ctx, func(q *store.Queries) error {
		var err error
		if st, err = s.repo.load(ctx, q, gameID); err != nil {
			return err
		}
		stateBefore = st.game.State
		if event, err = fn(st, now); err != nil {
			return err
		}
		return s.repo.save(ctx, q, st, now)
	})
	if err != nil {
		return err
	}
	if st.game.State != stateBefore {
		switch st.game.State {
		case string(schmubble.GameStateInProgress):
			event.Kind = EventStarted
		case string(schmubble.GameStateCompleted):
			event.Kind = EventFinished
			s.metrics.GameFinished("completed")
		case string(schmubble.GameStateAbandoned):
			event.Kind = EventAbandoned
			s.metrics.GameFinished("abandoned")
		}
	}
	if event.Kind == "" {
		event.Kind = EventUpdated
	}
	event.GameID, event.Version = st.game.ID, st.game.Version
	s.notifier.GameEvent(st.humanUserIDs(), event)
	s.afterChange(st)
	return nil
}

// afterChange hands the game to the bot worker when a bot is on turn.
func (s *Service) afterChange(st *state) {
	if cur := st.current(); cur != nil && cur.isBot() {
		s.bots.Schedule(st.game.ID)
	}
}

// startWhenReady starts the game once no invitation is pending anymore.
func (s *Service) startWhenReady(st *state, now time.Time) error {
	for _, p := range st.players {
		if p.row.InviteStatus == invitePending {
			return nil
		}
	}
	return s.start(st, now)
}

// start fills a fresh, shuffled bag and deals the racks. With fewer than
// two accepted players the engine abandons the game instead.
func (s *Service) start(st *state, now time.Time) error {
	bag, err := tiles.NewBagFromLanguage(st.lang)
	if err != nil {
		return fmt.Errorf("create bag: %w", err)
	}
	bag.Shuffle(s.seed())
	st.bag = *bag
	if err := st.engine().Start(); err != nil {
		return fmt.Errorf("start game: %w", err)
	}
	switch st.game.State {
	case string(schmubble.GameStateInProgress):
		st.game.StartedAt = &now
		st.game.TurnStartedAt = &now
	case string(schmubble.GameStateAbandoned):
		st.bag = tiles.Bag{}
		st.game.FinishedAt = &now
	}
	return nil
}

// apply makes a move of player p and advances the game.
func (s *Service) apply(st *state, p *player, input MoveInput, now time.Time) error {
	if st.game.State != string(schmubble.GameStateInProgress) {
		return domain.ErrGameNotInProgress
	}
	if !p.active() {
		return domain.ErrPlayerInactive
	}

	// A player may give up at any time, not only on their turn. The engine
	// only knows forfeits on turn, so this case is handled here.
	if input.Type == schmubble.MoveTypeForfeit && st.current() != p {
		p.row.Active = 0
		m := st.addMove(p, schmubble.MoveTypeForfeit, "", now)
		m.row.TurnNumber = int64(len(st.moves) + len(st.newMoves) - 1)
		s.metrics.Move(string(input.Type))
		return s.finishOrAdvance(st, now, false)
	}
	if st.current() != p {
		return domain.ErrNotYourTurn
	}

	eng := st.engine()
	var m *move
	switch input.Type {
	case schmubble.MoveTypePlace:
		placements, result, err := st.evaluate(p, input.Placements)
		if err != nil {
			return err
		}
		m = st.addMove(p, input.Type, board.EncodeTilePlacements(placements), now)
		m.row.Score = int64(result.Score)
		m.words = wordsOf(result)
	case schmubble.MoveTypeExchange:
		exchange, err := st.exchangeTiles(p, input.Exchange)
		if err != nil {
			return err
		}
		m = st.addMove(p, input.Type, tiles.EncodeTiles(exchange), now)
	case schmubble.MoveTypePass, schmubble.MoveTypeForfeit:
		m = st.addMove(p, input.Type, "", now)
	default:
		return domain.Invalid("unknown_move_type", "move type must be place, exchange, pass or forfeit")
	}
	if err := eng.ApplyMove(p.row.ID, p.isBot(), &moveAdapter{m}); err != nil {
		return applyError(err)
	}
	s.metrics.Move(string(input.Type))
	return s.finishOrAdvance(st, now, true)
}

// exchangeTiles checks the tiles a player wants to swap.
func (st *state) exchangeTiles(p *player, input []TileInput) ([]tiles.Tile, error) {
	if len(input) == 0 {
		return nil, domain.ErrNoTilesToExchange
	}
	exchange := make([]tiles.Tile, len(input))
	for i, in := range input {
		if in.IsJoker {
			exchange[i] = tiles.Joker()
			continue
		}
		letter, ok := st.letter(in.Letter)
		if !ok {
			return nil, &domain.InvalidMove{Code: CodeUnknownLetter}
		}
		exchange[i] = tiles.NewTile(letter, st.lang.LetterScores[letter])
	}
	if err := checkRack(p.rack, exchange); err != nil {
		return nil, domain.ErrTileNotInRack
	}
	if len(exchange) >= len(st.bag) {
		return nil, domain.ErrExchangeNotPossible
	}
	return exchange, nil
}

// finishOrAdvance ends the game when the rules say so, otherwise it passes
// the turn on. advance is false when the move did not end a turn.
func (s *Service) finishOrAdvance(st *state, now time.Time, advance bool) error {
	eng := st.engine()
	before := make(map[int64]int64, len(st.players))
	for _, p := range st.players {
		before[p.row.ID] = p.row.Score
	}
	err := eng.Finish()
	if errors.Is(err, schmubble.ErrGameCanNotBeFinished) {
		if advance || st.current() == nil || !st.current().active() {
			eng.Next()
		}
		st.game.TurnStartedAt = &now
		return nil
	}
	if err != nil {
		return fmt.Errorf("finish game: %w", err)
	}
	for _, p := range st.players {
		p.row.FinalAdjustment = p.row.Score - before[p.row.ID]
	}
	if result := eng.GetResult(); result != nil {
		for _, w := range result.Winner {
			if p := st.playerByID(w.GetID()); p != nil {
				p.row.Won = 1
			}
		}
	}
	st.game.FinishedAt = &now
	st.game.TurnStartedAt = nil
	return nil
}

// applyError maps errors of ApplyMove that the checks before did not catch.
func applyError(err error) error {
	switch {
	case errors.Is(err, schmubble.ErrNotPlayersTurn):
		return domain.ErrNotYourTurn
	case errors.Is(err, schmubble.ErrInvalidState):
		return domain.ErrGameNotInProgress
	case errors.Is(err, schmubble.ErrNoTilesToExchangeAvailable):
		return domain.ErrExchangeNotPossible
	case errors.Is(err, schmubble.ErrNoTilesToExchangeProvided):
		return domain.ErrNoTilesToExchange
	case errors.Is(err, schmubble.ErrTileNotInRack):
		return domain.ErrTileNotInRack
	}
	return placementError(err)
}

func cryptoSeed() int64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		slog.Error("read random seed", "error", err)
		return time.Now().UnixNano()
	}
	return int64(binary.LittleEndian.Uint64(b[:])) //nolint:gosec // any 64 bit value is a valid seed
}

type silent struct{}

func (silent) GameEvent([]int64, Event) {}

type noBots struct{}

func (noBots) Schedule(int64) {}
