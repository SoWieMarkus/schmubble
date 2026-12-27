// Package memstate runs a whole game of schmubble in memory, without a
// database around it. The state is a plain value that marshals to JSON, so a
// client can store it between moves and hand it back later.
//
// It drives the same rule engine (pkg/match) and move checks (pkg/rules)
// as the server. The mobile app uses it for offline games against bots.
package memstate

import (
	"errors"
	"fmt"
	"math/rand/v2"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/bot"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Errors of a move that are not about the placement itself. Rule violations
// of a placement are *rules.InvalidMove errors, exchange problems the errors
// of pkg/rules.
var (
	ErrGameNotInProgress = errors.New("the game is not running")
	ErrNotYourTurn       = errors.New("it is not the player's turn")
	ErrPlayerInactive    = errors.New("the player no longer takes part")
	ErrUnknownPlayer     = errors.New("unknown player")
	ErrUnknownMoveType   = errors.New("move type must be place, exchange, pass or forfeit")
	ErrNotEnoughPlayers  = errors.New("a game needs at least two players")
	ErrTooManyPlayers    = errors.New("a game has at most four players")
)

// MaxPlayers is the largest number of players in a game.
const MaxPlayers = 4

// Seat is a player taking part in a new game.
type Seat struct {
	// Bot is empty for a human player.
	Bot bot.Level
}

// Player is one player of a game.
type Player struct {
	ID int64 `json:"id"`
	// Empty for a human player.
	Bot       bot.Level `json:"bot,omitempty"`
	Rack      string    `json:"rack"`
	Score     int       `json:"score"`
	TurnOrder int       `json:"turnOrder"`
	Active    bool      `json:"active"`
	Won       bool      `json:"won"`
	// Points added or removed by the final settlement of the racks.
	FinalAdjustment int `json:"finalAdjustment"`
}

// IsBot reports whether a computer plays for p.
func (p *Player) IsBot() bool { return p.Bot != "" }

// Move is one move made in a game.
type Move struct {
	Turn     int            `json:"turn"`
	PlayerID int64          `json:"playerId"`
	Type     match.MoveType `json:"type"`
	// Encoded placements for place, encoded tiles for exchange, empty else.
	Payload string       `json:"payload"`
	Score   int          `json:"score"`
	Words   []rules.Word `json:"words"`
	// Encoded rack of the player before the move. Empty for moves made
	// before it was recorded.
	Rack string `json:"rack,omitempty"`
}

// Game is the complete state of a game.
type Game struct {
	Language language.Code `json:"language"`
	// The empty board, see board.Board.Encode.
	Layout  string          `json:"layout"`
	Bag     string          `json:"bag"`
	State   match.GameState `json:"state"`
	Current int             `json:"current"`
	Players []*Player       `json:"players"`
	Moves   []*Move         `json:"moves"`
}

// New starts a game on layout with the bag of mode, shuffled by seed. Players get the
// ids 1 to n in the order of seats, which is also their turn order. seed
// also picks the player who moves first.
func New(lang *language.Language, layout *board.Board, mode match.Mode, seats []Seat, seed int64) (*Game, error) {
	if len(seats) < match.MinRequiredPlayers {
		return nil, ErrNotEnoughPlayers
	}
	if len(seats) > MaxPlayers {
		return nil, ErrTooManyPlayers
	}
	bag, err := mode.NewBag(lang)
	if err != nil {
		return nil, fmt.Errorf("create bag: %w", err)
	}
	bag.Shuffle(seed)
	g := &Game{
		Language: lang.Code,
		Layout:   layout.Encode(),
		Bag:      bag.Encode(),
		State:    match.GameStateWaitingForPlayers,
		Players:  make([]*Player, len(seats)),
		Moves:    []*Move{},
	}
	for i, s := range seats {
		g.Players[i] = &Player{ID: int64(i + 1), Bot: s.Bot, Active: true}
	}
	r, err := g.load(lang)
	if err != nil {
		return nil, err
	}
	first := rand.New(rand.NewPCG(uint64(seed), 1)).Uint64() //nolint:gosec // fairness, not security
	if err := r.engine().Start(first); err != nil {
		return nil, fmt.Errorf("start game: %w", err)
	}
	r.save()
	return g, nil
}

// Player returns the player with id, nil if there is none.
func (g *Game) Player(id int64) *Player {
	for _, p := range g.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// CurrentPlayer returns the player on turn while the game is in progress.
func (g *Game) CurrentPlayer() *Player {
	if g.State != match.GameStateInProgress {
		return nil
	}
	for _, p := range g.Players {
		if p.TurnOrder == g.Current {
			return p
		}
	}
	return nil
}

// Board returns the board with every tile placed so far.
func (g *Game) Board() (*board.Board, error) {
	return replay(g.Layout, g.Moves)
}

// replay places the tiles of every place move on the empty layout.
func replay(layout string, moves []*Move) (*board.Board, error) {
	b, err := board.FromString(layout)
	if err != nil {
		return nil, fmt.Errorf("invalid layout: %w", err)
	}
	for _, m := range moves {
		if m.Type != match.MoveTypePlace {
			continue
		}
		placements, err := board.DecodeTilePlacements(m.Payload)
		if err != nil {
			return nil, fmt.Errorf("move %d has an invalid payload: %w", m.Turn, err)
		}
		if err := b.SetTile(placements...); err != nil {
			return nil, fmt.Errorf("move %d cannot be replayed: %w", m.Turn, err)
		}
	}
	return b, nil
}

// Preview checks a placement of the player on turn without playing it.
func (g *Game) Preview(lang *language.Language, input []rules.PlacementInput) (*board.Result, error) {
	cur := g.CurrentPlayer()
	if cur == nil {
		return nil, ErrGameNotInProgress
	}
	b, err := g.Board()
	if err != nil {
		return nil, err
	}
	rack, err := tiles.DecodeRack(cur.Rack)
	if err != nil {
		return nil, fmt.Errorf("player %d has an invalid rack: %w", cur.ID, err)
	}
	_, result, err := rules.Evaluate(lang, b, rack, input)
	return result, err
}

// BotTurn returns the turn of the bot that is on move. ok is false when no
// bot is on move.
func (g *Game) BotTurn(lang *language.Language) (turn bot.Turn, ok bool, err error) {
	cur := g.CurrentPlayer()
	if cur == nil || !cur.IsBot() {
		return bot.Turn{}, false, nil
	}
	b, err := g.Board()
	if err != nil {
		return bot.Turn{}, false, err
	}
	rack, err := tiles.DecodeRack(cur.Rack)
	if err != nil {
		return bot.Turn{}, false, fmt.Errorf("player %d has an invalid rack: %w", cur.ID, err)
	}
	bag, err := tiles.DecodeBag(g.Bag)
	if err != nil {
		return bot.Turn{}, false, fmt.Errorf("invalid bag: %w", err)
	}
	return bot.Turn{Level: cur.Bot, Board: b, Rack: rack, Language: lang, BagCount: len(bag)}, true, nil
}

// Play makes a move of the player with playerID and advances the game. On
// an error the game is left unchanged.
//
// A player may forfeit at any time, every other move needs the turn.
func (g *Game) Play(lang *language.Language, playerID int64, input rules.MoveInput) (*Move, error) {
	r, err := g.load(lang)
	if err != nil {
		return nil, err
	}
	m, err := r.play(playerID, input)
	if err != nil {
		return nil, err
	}
	r.save()
	return m, nil
}

// run is a game decoded for the engine. Changes are written back to the
// game by save, so a failed move leaves it untouched.
type run struct {
	game    *Game
	lang    *language.Language
	bag     tiles.Bag
	state   match.GameState
	current int
	players []*runPlayer
	moves   []*Move
}

type runPlayer struct {
	Player
	rack tiles.Rack
}

func (g *Game) load(lang *language.Language) (*run, error) {
	if lang.Code != g.Language {
		return nil, fmt.Errorf("game is in %q, got language %q", g.Language, lang.Code)
	}
	bag, err := tiles.DecodeBag(g.Bag)
	if err != nil {
		return nil, fmt.Errorf("invalid bag: %w", err)
	}
	r := &run{game: g, lang: lang, bag: bag, state: g.State, current: g.Current}
	for _, p := range g.Players {
		rack, err := tiles.DecodeRack(p.Rack)
		if err != nil {
			return nil, fmt.Errorf("player %d has an invalid rack: %w", p.ID, err)
		}
		r.players = append(r.players, &runPlayer{Player: *p, rack: rack})
	}
	for _, m := range g.Moves {
		copied := *m
		r.moves = append(r.moves, &copied)
	}
	return r, nil
}

func (r *run) save() {
	g := r.game
	g.Bag = r.bag.Encode()
	g.State = r.state
	g.Current = r.current
	for i, p := range r.players {
		updated := p.Player
		updated.Rack = p.rack.Encode()
		g.Players[i] = &updated
	}
	g.Moves = r.moves
	if g.Moves == nil {
		g.Moves = []*Move{}
	}
}

func (r *run) player(id int64) *runPlayer {
	for _, p := range r.players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (r *run) currentPlayer() *runPlayer {
	if r.state != match.GameStateInProgress {
		return nil
	}
	for _, p := range r.players {
		if p.TurnOrder == r.current {
			return p
		}
	}
	return nil
}

func (r *run) board() (*board.Board, error) {
	return replay(r.game.Layout, r.moves)
}

func (r *run) engine() *match.Match {
	players := make([]match.Player, len(r.players))
	for i, p := range r.players {
		players[i] = &playerAdapter{p}
	}
	moves := make([]match.Move, len(r.moves))
	for i, m := range r.moves {
		moves[i] = &moveAdapter{m}
	}
	return match.New(&gameAdapter{r}, players, moves, r.lang)
}

func (r *run) play(playerID int64, input rules.MoveInput) (*Move, error) {
	if r.state != match.GameStateInProgress {
		return nil, ErrGameNotInProgress
	}
	p := r.player(playerID)
	if p == nil {
		return nil, ErrUnknownPlayer
	}
	if !p.Active {
		return nil, ErrPlayerInactive
	}

	// The engine only knows forfeits on turn, a forfeit out of turn is
	// handled here.
	if input.Type == match.MoveTypeForfeit && r.currentPlayer() != p {
		p.Active = false
		m := &Move{Turn: len(r.moves), PlayerID: p.ID, Type: input.Type, Words: []rules.Word{}, Rack: p.rack.Encode()}
		r.moves = append(r.moves, m)
		return m, r.finishOrAdvance(false)
	}
	if r.currentPlayer() != p {
		return nil, ErrNotYourTurn
	}

	m := &Move{PlayerID: p.ID, Type: input.Type, Words: []rules.Word{}, Rack: p.rack.Encode()}
	switch input.Type {
	case match.MoveTypePlace:
		b, err := r.board()
		if err != nil {
			return nil, err
		}
		placements, result, err := rules.Evaluate(r.lang, b, p.rack, input.Placements)
		if err != nil {
			return nil, err
		}
		m.Payload = board.EncodeTilePlacements(placements)
		m.Score = result.Score
		m.Words = rules.WordsOf(result)
	case match.MoveTypeExchange:
		exchange, err := rules.ExchangeTiles(r.lang, p.rack, len(r.bag), input.Exchange)
		if err != nil {
			return nil, err
		}
		m.Payload = tiles.EncodeTiles(exchange)
	case match.MoveTypePass, match.MoveTypeForfeit:
	default:
		return nil, ErrUnknownMoveType
	}
	eng := r.engine()
	if err := eng.ApplyMove(p.ID, p.IsBot(), &moveAdapter{m}); err != nil {
		return nil, applyError(err)
	}
	r.moves = append(r.moves, m)
	return m, r.finishOrAdvance(true)
}

// finishOrAdvance ends the game when the rules say so, otherwise it passes
// the turn on. advance is false when the move did not end a turn.
func (r *run) finishOrAdvance(advance bool) error {
	eng := r.engine()
	before := make(map[int64]int, len(r.players))
	for _, p := range r.players {
		before[p.ID] = p.Score
	}
	err := eng.Finish()
	if errors.Is(err, match.ErrGameCanNotBeFinished) {
		if cur := r.currentPlayer(); advance || cur == nil || !cur.Active {
			eng.Next()
		}
		return nil
	}
	if err != nil {
		return fmt.Errorf("finish game: %w", err)
	}
	for _, p := range r.players {
		p.FinalAdjustment = p.Score - before[p.ID]
	}
	if result := eng.GetResult(); result != nil {
		for _, w := range result.Winner {
			if p := r.player(w.GetID()); p != nil {
				p.Won = true
			}
		}
	}
	return nil
}

// applyError maps errors of ApplyMove that the checks before did not catch.
func applyError(err error) error {
	switch {
	case errors.Is(err, match.ErrNotPlayersTurn):
		return ErrNotYourTurn
	case errors.Is(err, match.ErrInvalidState):
		return ErrGameNotInProgress
	case errors.Is(err, match.ErrNoTilesToExchangeAvailable):
		return rules.ErrExchangeNotPossible
	case errors.Is(err, match.ErrNoTilesToExchangeProvided):
		return rules.ErrNoTilesToExchange
	case errors.Is(err, match.ErrTileNotInRack):
		return rules.ErrTileNotInRack
	}
	return rules.PlacementError(err)
}

type gameAdapter struct{ r *run }

func (a *gameAdapter) GetID() int64         { return 0 }
func (a *gameAdapter) GetBag() tiles.Bag    { return a.r.bag }
func (a *gameAdapter) SetBag(bag tiles.Bag) { a.r.bag = bag }

// GetBoard returns a fresh empty board, the engine places the tiles on it.
func (a *gameAdapter) GetBoard() *board.Board {
	b, err := board.FromString(a.r.game.Layout)
	if err != nil {
		panic(fmt.Sprintf("invalid layout: %v", err))
	}
	return b
}
func (a *gameAdapter) GetState() match.GameState   { return a.r.state }
func (a *gameAdapter) SetState(s match.GameState)  { a.r.state = s }
func (a *gameAdapter) GetCurrentPlayerIndex() int  { return a.r.current }
func (a *gameAdapter) SetCurrentPlayerIndex(i int) { a.r.current = i }

type playerAdapter struct{ p *runPlayer }

func (a *playerAdapter) GetID() int64            { return a.p.ID }
func (a *playerAdapter) IsBot() bool             { return a.p.IsBot() }
func (a *playerAdapter) GetRack() tiles.Rack     { return a.p.rack }
func (a *playerAdapter) SetRack(rack tiles.Rack) { a.p.rack = rack }
func (a *playerAdapter) Pending() bool           { return false }
func (a *playerAdapter) Ready() bool             { return true }
func (a *playerAdapter) IsActive() bool          { return a.p.Active }
func (a *playerAdapter) Forfeit()                { a.p.Active = false }
func (a *playerAdapter) GetTurnOrder() int       { return a.p.TurnOrder }
func (a *playerAdapter) SetTurnOrder(order int)  { a.p.TurnOrder = order }
func (a *playerAdapter) GetScore() int           { return a.p.Score }
func (a *playerAdapter) AddScore(points int)     { a.p.Score += points }

type moveAdapter struct{ m *Move }

func (a *moveAdapter) GetType() match.MoveType { return a.m.Type }
func (a *moveAdapter) GetPayload() string      { return a.m.Payload }
func (a *moveAdapter) GetTurnNumber() int      { return a.m.Turn }
func (a *moveAdapter) SetTurnNumber(n int)     { a.m.Turn = n }
