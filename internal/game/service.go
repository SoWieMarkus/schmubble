// Package game runs asynchronous games: creating them with invitations,
// starting them once everybody answered, the moves of humans and bots and
// the views the website shows. The rules themselves live in pkg/match,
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

	"github.com/SoWieMarkus/gokit/apperr"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/meta"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// MaxPlayers is the largest number of seats in a game.
const MaxPlayers = 4

// MaxActiveGames is the most waiting or running games a human may take part
// in at once, pending invitations included. Bots have no limit.
const MaxActiveGames = 30

// TurnTimeout is how long a human may take for a turn. After it the game is
// forfeited for them automatically, see ForfeitOverdue. Apps show the
// deadline from forfeitAt and never need this value themselves.
const TurnTimeout = 72 * time.Hour

// timeoutPayload marks forfeit moves the server made because the turn timed out.
const timeoutPayload = "timeout"

// errNotOverdue skips a game that is no longer overdue.
var errNotOverdue = errors.New("game is not overdue")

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

// Presence tells whether a user is connected right now.
type Presence interface {
	IsOnline(userID int64) bool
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

// Preview is the result of checking a placement without playing it.
type Preview struct {
	Valid bool
	Score int
	Words []Word
	// Set when Valid is false.
	Error *rules.InvalidMove
}

type Service struct {
	repo     *repository
	friends  FriendChecker
	metrics  *metrics.Metrics
	notifier Notifier
	presence Presence
	emoter   Emoter
	bots     BotScheduler
	now      func() time.Time
	seed     func() int64
	first    func() uint64 // picks who moves first, see match.Match.Start
	assists  *assistCache
	analyses *analysisCache
	// emoteLimit throttles the emotes of each player.
	emoteLimit *emoteLimiter
}

func NewService(st *store.Store, friends FriendChecker, m *metrics.Metrics) *Service {
	return &Service{
		repo:       newRepository(st),
		friends:    friends,
		metrics:    m,
		notifier:   silent{},
		presence:   offline{},
		emoter:     noEmotes{},
		bots:       noBots{},
		now:        func() time.Time { return time.Now().UTC() },
		seed:       cryptoSeed,
		first:      func() uint64 { return uint64(cryptoSeed()) }, //nolint:gosec // any value is fine
		assists:    newAssistCache(),
		analyses:   newAnalysisCache(),
		emoteLimit: newEmoteLimiter(),
	}
}

// SetNotifier connects the service to live push notifications.
func (s *Service) SetNotifier(n Notifier) { s.notifier = n }

// SetPresence connects the service to live presence of players.
func (s *Service) SetPresence(p Presence) { s.presence = p }

// SetBotScheduler connects the service to the bot worker.
func (s *Service) SetBotScheduler(b BotScheduler) { s.bots = b }

// SetFirstPlayer replaces the random pick of who moves first, see
// match.Match.Start. Tests use it for a predictable start.
func (s *Service) SetFirstPlayer(first func() uint64) { s.first = first }

// Create starts a new game on the board preset boardName, the default one
// when it is empty, with the assists of opts for every player. The board
// decides the mode of the game, see match.ModeOf. Bots join
// right away, friends are invited. A game with bots only starts immediately.
func (s *Service) Create(ctx context.Context, creatorID int64, code, boardName string, opponents []Opponent, opts assist.Options) (int64, error) {
	lang, err := languages.GetLanguage(language.Code(code))
	if err != nil {
		return 0, meta.ErrLanguageNotFound
	}
	if boardName == "" {
		boardName = board.DefaultPreset
	}
	layout, err := board.Preset(boardName)
	if err != nil {
		return 0, apperr.Invalid("unknown_board", "this board does not exist")
	}
	if len(opponents) == 0 {
		return 0, ErrNotEnoughPlayers
	}
	if len(opponents)+1 > MaxPlayers {
		return 0, ErrTooManyPlayers
	}
	seats := []newPlayer{{userID: &creatorID, accepted: true}}
	seen := map[int64]bool{creatorID: true}
	seenBots := map[string]bool{}
	invited := []int64{}
	for _, o := range opponents {
		if o.UserID == 0 {
			b, ok := bots.Get(o.Bot)
			if !ok {
				return 0, apperr.Invalid("unknown_bot", "this bot does not exist")
			}
			if !b.AvailableAt(s.now()) {
				return 0, apperr.Invalid("bot_unavailable", "this bot can not be invited at the moment")
			}
			if seenBots[b.ID] {
				return 0, ErrDuplicatePlayer
			}
			seenBots[b.ID] = true
			level, id := BotLevel(b.Level), b.ID
			seats = append(seats, newPlayer{botLevel: &level, botID: &id, accepted: true})
			continue
		}
		if seen[o.UserID] {
			return 0, ErrDuplicatePlayer
		}
		seen[o.UserID] = true
		ok, err := s.friends.AreFriends(ctx, creatorID, o.UserID)
		if err != nil {
			return 0, err
		}
		if !ok {
			return 0, ErrInviteNotFriend
		}
		id := o.UserID
		seats = append(seats, newPlayer{userID: &id})
		invited = append(invited, id)
	}
	var st *state
	now := s.now()
	err = s.repo.inTx(ctx, func(q *store.Queries) error {
		if err := s.checkActiveGames(ctx, q, creatorID, ErrTooManyGames); err != nil {
			return err
		}
		for _, id := range invited {
			if err := s.checkActiveGames(ctx, q, id, ErrOpponentTooManyGames); err != nil {
				return err
			}
		}
		id, err := s.repo.create(ctx, q, lang, layout.Encode(), match.ModeOf(boardName), creatorID, seats, opts, now)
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

// checkActiveGames fails with full when userID already takes part in
// MaxActiveGames games.
func (s *Service) checkActiveGames(ctx context.Context, q *store.Queries, userID int64, full error) error {
	n, err := s.repo.activeGameCount(ctx, q, userID)
	if err != nil {
		return err
	}
	if n >= MaxActiveGames {
		return full
	}
	return nil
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
			return Event{}, ErrNotAPlayer
		}
		if st.game.State != string(match.GameStateWaitingForPlayers) {
			return Event{}, ErrNotWaiting
		}
		if p.row.InviteStatus != invitePending {
			return Event{}, ErrInviteNotPending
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
			return Event{}, ErrNotAPlayer
		}
		if st.game.CreatedBy == nil || *st.game.CreatedBy != userID {
			return Event{}, ErrOnlyCreatorCanCancel
		}
		if st.game.State != string(match.GameStateWaitingForPlayers) {
			return Event{}, ErrNotWaiting
		}
		st.game.State = string(match.GameStateAbandoned)
		st.game.FinishedAt = &now
		return Event{ActorPlayerID: p.row.ID}, nil
	})
}

// Play makes a move for userID.
func (s *Service) Play(ctx context.Context, userID, gameID int64, input MoveInput) error {
	return s.change(ctx, gameID, func(st *state, now time.Time) (Event, error) {
		p := st.playerByUser(userID)
		if p == nil {
			return Event{}, ErrNotAPlayer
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
		return Preview{}, ErrNotAPlayer
	}
	if st.game.State != string(match.GameStateInProgress) {
		return Preview{}, ErrNotInProgress
	}
	_, result, err := st.evaluate(p, input)
	var invalid *rules.InvalidMove
	if errors.As(err, &invalid) {
		return Preview{Valid: false, Words: []Word{}, Error: invalid}, nil
	}
	if err != nil {
		return Preview{}, err
	}
	return Preview{Valid: true, Score: result.Score, Words: rules.WordsOf(result)}, nil
}

// View loads a game as seen by userID.
func (s *Service) View(ctx context.Context, userID, gameID int64) (*View, error) {
	st, err := s.repo.load(ctx, s.repo.st.Queries, gameID)
	if err != nil {
		return nil, err
	}
	p := st.playerByUser(userID)
	if p == nil {
		return nil, ErrNotAPlayer
	}
	return &View{st: st, me: p, presence: s.presence}, nil
}

// Filter selects games for List.
type Filter string

const (
	FilterActive   Filter = "active"
	FilterFinished Filter = "finished"
)

// List returns the latest 100 games of userID, most recently changed first.
func (s *Service) List(ctx context.Context, userID int64, filter Filter) ([]*View, error) {
	states := []string{string(match.GameStateWaitingForPlayers), string(match.GameStateInProgress)}
	if filter == FilterFinished {
		states = []string{string(match.GameStateCompleted), string(match.GameStateAbandoned)}
	}
	games, err := s.repo.summaries(ctx, userID, states)
	if err != nil {
		return nil, err
	}
	views := make([]*View, 0, len(games))
	for _, st := range games {
		views = append(views, &View{st: st, me: st.playerByUser(userID), presence: s.presence})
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
				return Event{}, ErrNotAPlayer
			}
			switch st.game.State {
			case string(match.GameStateWaitingForPlayers):
				if st.game.CreatedBy != nil && *st.game.CreatedBy == userID {
					st.game.State = string(match.GameStateAbandoned)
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
				if err := s.apply(st, p, MoveInput{Type: match.MoveTypeForfeit}, now); err != nil {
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

// ForfeitOverdue forfeits every game for the human on turn who has not moved
// for TurnTimeout. A background job calls it regularly, so the other players
// learn of the result right away and not only when somebody opens the game.
// It returns the number of forfeited games.
func (s *Service) ForfeitOverdue(ctx context.Context) (int, error) {
	ids, err := s.repo.overdueGameIDs(ctx, s.now().Add(-TurnTimeout))
	if err != nil {
		return 0, err
	}
	n := 0
	var errs []error
	for _, id := range ids {
		err := s.change(ctx, id, func(st *state, now time.Time) (Event, error) {
			cur := st.current()
			deadline := st.forfeitAt()
			// The player may have moved since the games were listed.
			if cur == nil || deadline == nil || now.Before(*deadline) {
				return Event{}, errNotOverdue
			}
			eng := st.engine()
			m := st.addMove(cur, match.MoveTypeForfeit, timeoutPayload, now)
			if err := eng.ApplyMove(cur.row.ID, false, &moveAdapter{m}); err != nil {
				return Event{}, applyError(err)
			}
			s.metrics.Move(string(match.MoveTypeForfeit))
			if err := s.finishOrAdvance(st, now, true); err != nil {
				return Event{}, err
			}
			return Event{Kind: EventMove, ActorPlayerID: cur.row.ID}, nil
		})
		switch {
		case err == nil:
			n++
		case errors.Is(err, errNotOverdue), errors.Is(err, ErrChanged):
		default:
			errs = append(errs, fmt.Errorf("forfeit game %d: %w", id, err))
		}
	}
	return n, errors.Join(errs...)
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
		case string(match.GameStateInProgress):
			event.Kind = EventStarted
		case string(match.GameStateCompleted):
			event.Kind = EventFinished
			s.metrics.GameFinished("completed")
		case string(match.GameStateAbandoned):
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

// start fills a fresh, shuffled bag, deals the racks and picks a random
// player to move first. With fewer than
// two accepted players the engine abandons the game instead.
func (s *Service) start(st *state, now time.Time) error {
	bag, err := st.mode().NewBag(st.lang)
	if err != nil {
		return fmt.Errorf("create bag: %w", err)
	}
	bag.Shuffle(s.seed())
	st.bag = *bag
	if err := st.engine().Start(s.first()); err != nil {
		return fmt.Errorf("start game: %w", err)
	}
	switch st.game.State {
	case string(match.GameStateInProgress):
		st.game.StartedAt = &now
		st.game.TurnStartedAt = &now
	case string(match.GameStateAbandoned):
		st.bag = tiles.Bag{}
		st.game.FinishedAt = &now
	}
	return nil
}

// apply makes a move of player p and advances the game.
func (s *Service) apply(st *state, p *player, input MoveInput, now time.Time) error {
	if st.game.State != string(match.GameStateInProgress) {
		return ErrNotInProgress
	}
	if !p.active() {
		return ErrPlayerInactive
	}

	// A player may give up at any time, not only on their turn. The engine
	// only knows forfeits on turn, so this case is handled here.
	if input.Type == match.MoveTypeForfeit && st.current() != p {
		p.row.Active = 0
		m := st.addMove(p, match.MoveTypeForfeit, "", now)
		m.row.TurnNumber = int64(len(st.moves) + len(st.newMoves) - 1)
		s.metrics.Move(string(input.Type))
		return s.finishOrAdvance(st, now, false)
	}
	if st.current() != p {
		return ErrNotYourTurn
	}

	eng := st.engine()
	var m *move
	switch input.Type {
	case match.MoveTypePlace:
		placements, result, err := st.evaluate(p, input.Placements)
		if err != nil {
			return err
		}
		m = st.addMove(p, input.Type, board.EncodeTilePlacements(placements), now)
		m.row.Score = int64(result.Score)
		m.words = rules.WordsOf(result)
	case match.MoveTypeExchange:
		exchange, err := st.exchangeTiles(p, input.Exchange)
		if err != nil {
			return err
		}
		m = st.addMove(p, input.Type, tiles.EncodeTiles(exchange), now)
	case match.MoveTypePass, match.MoveTypeForfeit:
		m = st.addMove(p, input.Type, "", now)
	default:
		return apperr.Invalid("unknown_move_type", "move type must be place, exchange, pass or forfeit")
	}
	if err := eng.ApplyMove(p.row.ID, p.isBot(), &moveAdapter{m}); err != nil {
		return applyError(err)
	}
	s.metrics.Move(string(input.Type))
	return s.finishOrAdvance(st, now, true)
}

// exchangeTiles checks the tiles a player wants to swap.
func (st *state) exchangeTiles(p *player, input []TileInput) ([]tiles.Tile, error) {
	exchange, err := rules.ExchangeTiles(st.lang, p.rack, len(st.bag), input)
	switch {
	case errors.Is(err, rules.ErrNoTilesToExchange):
		return nil, ErrNoTilesToExchange
	case errors.Is(err, rules.ErrTileNotInRack):
		return nil, ErrTileNotInRack
	case errors.Is(err, rules.ErrExchangeNotPossible):
		return nil, ErrExchangeNotPossible
	}
	return exchange, err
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
	if errors.Is(err, match.ErrGameCanNotBeFinished) {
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
	case errors.Is(err, match.ErrNotPlayersTurn):
		return ErrNotYourTurn
	case errors.Is(err, match.ErrInvalidState):
		return ErrNotInProgress
	case errors.Is(err, match.ErrNoTilesToExchangeAvailable):
		return ErrExchangeNotPossible
	case errors.Is(err, match.ErrNoTilesToExchangeProvided):
		return ErrNoTilesToExchange
	case errors.Is(err, match.ErrTileNotInRack):
		return ErrTileNotInRack
	}
	return rules.PlacementError(err)
}

func cryptoSeed() int64 {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		slog.Error("read random seed", "error", err)
		return time.Now().UnixNano()
	}
	return int64(binary.LittleEndian.Uint64(b[:])) //nolint:gosec // any 64 bit value is a valid seed
}

// CoPlayerIDs lists the other accounts userID shares a waiting or running
// game with, to tell them about presence.
func (s *Service) CoPlayerIDs(ctx context.Context, userID int64) ([]int64, error) {
	return s.repo.coPlayerIDs(ctx, userID)
}

type offline struct{}

func (offline) IsOnline(int64) bool { return false }

type silent struct{}

func (silent) GameEvent([]int64, Event) {}

type noBots struct{}

func (noBots) Schedule(int64) {}
