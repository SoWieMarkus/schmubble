// Package core is the game engine of the mobile apps, bound to Kotlin and
// Swift with gomobile. It wraps the packages the server uses (pkg/rules,
// pkg/solver, pkg/bot, pkg/match/memstate), so a move is judged and scored
// the same way online and offline.
//
// gomobile only passes simple types, so the API takes and returns JSON
// strings. It holds no game state: the app stores the state JSON between
// moves and hands it back. Only loaded languages are kept, by the content id
// of their dictionary.
//
// Rule violations are not errors: they come back as a result with an error
// code the app translates (the codes of pkg/rules plus the ones below).
// Errors mean malformed input or an unknown dictionary.
package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"

	"github.com/SoWieMarkus/schmubble/mobile/core/schema"
	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/bot"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/match/memstate"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// Version is the version of the core. The server's content manifest names
// the lowest version that can read its files (minCoreVersion).
const Version = 1

// Error codes of game moves, in addition to the placement codes of
// pkg/rules.
const (
	CodeGameNotInProgress   = "game_not_in_progress"
	CodeNotYourTurn         = "not_your_turn"
	CodePlayerInactive      = "player_inactive"
	CodeUnknownPlayer       = "unknown_player"
	CodeUnknownMoveType     = "unknown_move_type"
	CodeNoTilesToExchange   = "no_tiles"
	CodeExchangeNotPossible = "exchange_not_possible"
)

// errUnknownDictionary is returned for a dictionary id that was not loaded.
var errUnknownDictionary = errors.New("dictionary not loaded")

var (
	mu    sync.RWMutex
	langs = map[string]*language.Language{}
)

// CoreVersion returns Version.
func CoreVersion() int {
	return Version
}

// LoadLanguage loads a language from its JSON description and its encoded
// dictionary, as served by /content, and returns the content id of the
// dictionary. Every other call names the language by this id. Loading the
// same dictionary again is cheap.
func LoadLanguage(meta, dictionary []byte) (string, error) {
	lang, err := language.New(meta, dictionary)
	if err != nil {
		return "", err
	}
	mu.Lock()
	defer mu.Unlock()
	if loaded, ok := langs[lang.DictionaryID]; ok && loaded.Code == lang.Code {
		return loaded.DictionaryID, nil
	}
	langs[lang.DictionaryID] = lang
	return lang.DictionaryID, nil
}

// UnloadLanguage frees a loaded dictionary.
func UnloadLanguage(dictionaryID string) {
	mu.Lock()
	defer mu.Unlock()
	delete(langs, dictionaryID)
}

// IsLoaded reports whether a dictionary is loaded.
func IsLoaded(dictionaryID string) bool {
	mu.RLock()
	defer mu.RUnlock()
	_, ok := langs[dictionaryID]
	return ok
}

func lookup(dictionaryID string) (*language.Language, error) {
	mu.RLock()
	defer mu.RUnlock()
	lang, ok := langs[dictionaryID]
	if !ok {
		return nil, fmt.Errorf("%w: %s", errUnknownDictionary, dictionaryID)
	}
	return lang, nil
}

func toInputs(placements []schema.Placement) []rules.PlacementInput {
	in := make([]rules.PlacementInput, len(placements))
	for i, p := range placements {
		in[i] = rules.PlacementInput{Row: p.Row, Column: p.Column, Letter: p.Letter, IsJoker: p.IsJoker}
	}
	return in
}

func fromPlacements(placements []board.TilePlacement) []schema.Placement {
	out := make([]schema.Placement, len(placements))
	for i, p := range placements {
		out[i] = schema.Placement{
			Row:     p.Coordinate.Row,
			Column:  p.Coordinate.Column,
			Letter:  string(p.Tile.Letter),
			Score:   p.Tile.Score,
			IsJoker: p.Tile.IsJoker,
		}
	}
	return out
}

func position(req schema.PositionRequest) (*board.Board, tiles.Rack, error) {
	b, err := board.FromString(req.Board)
	if err != nil {
		return nil, nil, fmt.Errorf("board: %w", err)
	}
	if req.Tiles != "" {
		placed, err := board.DecodeTilePlacements(req.Tiles)
		if err != nil {
			return nil, nil, fmt.Errorf("tiles: %w", err)
		}
		if err := b.SetTile(placed...); err != nil {
			return nil, nil, fmt.Errorf("tiles: %w", err)
		}
	}
	rack, err := tiles.DecodeRack(req.Rack)
	if err != nil {
		return nil, nil, fmt.Errorf("rack: %w", err)
	}
	return b, rack, nil
}

func decode[T any](raw string) (T, error) {
	var v T
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return v, fmt.Errorf("invalid request: %w", err)
	}
	return v, nil
}

func encode(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// moveError turns a rule violation into a schema.MoveError. ok is false for
// other errors.
func moveError(err error) (e *schema.MoveError, ok bool) {
	var invalid *rules.InvalidMove
	switch {
	case errors.As(err, &invalid):
		return &schema.MoveError{Code: invalid.Code, Word: invalid.Word}, true
	case errors.Is(err, memstate.ErrGameNotInProgress):
		return &schema.MoveError{Code: CodeGameNotInProgress}, true
	case errors.Is(err, memstate.ErrNotYourTurn):
		return &schema.MoveError{Code: CodeNotYourTurn}, true
	case errors.Is(err, memstate.ErrPlayerInactive):
		return &schema.MoveError{Code: CodePlayerInactive}, true
	case errors.Is(err, memstate.ErrUnknownPlayer):
		return &schema.MoveError{Code: CodeUnknownPlayer}, true
	case errors.Is(err, memstate.ErrUnknownMoveType):
		return &schema.MoveError{Code: CodeUnknownMoveType}, true
	case errors.Is(err, rules.ErrNoTilesToExchange):
		return &schema.MoveError{Code: CodeNoTilesToExchange}, true
	case errors.Is(err, rules.ErrTileNotInRack):
		return &schema.MoveError{Code: rules.CodeTileNotInRack}, true
	case errors.Is(err, rules.ErrExchangeNotPossible):
		return &schema.MoveError{Code: CodeExchangeNotPossible}, true
	}
	return nil, false
}

// BoardPresets lists the boards a game can be played on, the default first,
// as a JSON array of schema.BoardPreset.
func BoardPresets() (string, error) {
	presets := []schema.BoardPreset{}
	for _, name := range board.GamePresets() {
		b, err := board.Preset(name)
		if err != nil {
			return "", err
		}
		presets = append(presets, schema.BoardPreset{Name: name, Mode: string(match.ModeOf(name)), Layout: b.Encode()})
	}
	return encode(presets)
}

// Preview checks and scores placements in a position, for example a level.
// request is a schema.PreviewRequest, the result a schema.PreviewResult.
func Preview(dictionaryID, request string) (string, error) {
	lang, err := lookup(dictionaryID)
	if err != nil {
		return "", err
	}
	req, err := decode[schema.PreviewRequest](request)
	if err != nil {
		return "", err
	}
	b, rack, err := position(req.PositionRequest)
	if err != nil {
		return "", err
	}
	_, result, err := rules.Evaluate(lang, b, rack, toInputs(req.Placements))
	if e, ok := moveError(err); ok {
		return encode(schema.PreviewResult{Words: []rules.Word{}, Error: e})
	}
	if err != nil {
		return "", err
	}
	return encode(schema.PreviewResult{Valid: true, Score: result.Score, Words: rules.WordsOf(result)})
}

// Solve lists the legal moves of a position, best first. request is a
// schema.SolveRequest, the result a JSON array of schema.SolvedMove.
func Solve(dictionaryID, request string) (string, error) {
	lang, err := lookup(dictionaryID)
	if err != nil {
		return "", err
	}
	req, err := decode[schema.SolveRequest](request)
	if err != nil {
		return "", err
	}
	b, rack, err := position(req.PositionRequest)
	if err != nil {
		return "", err
	}
	moves := solver.NewSolver(b, lang).Solve(rack)
	solver.SortBestFirst(moves)
	if req.Limit > 0 && len(moves) > req.Limit {
		moves = moves[:req.Limit]
	}
	out := make([]schema.SolvedMove, len(moves))
	for i, m := range moves {
		out[i] = schema.SolvedMove{Placements: fromPlacements(m.Placements), Score: m.Score, Words: []rules.Word{}}
		// Words come from the engine, the solver result only knows the score.
		if _, result, err := rules.Evaluate(lang, b, rack, toInputs(out[i].Placements)); err == nil {
			out[i].Words = rules.WordsOf(result)
		}
	}
	return encode(out)
}

// NewGame starts an offline game with the language of dictionaryID.
// request is a schema.NewGameRequest, the result the state of the game (see
// memstate.Game), which Play and BotMove take.
func NewGame(dictionaryID, request string) (string, error) {
	lang, err := lookup(dictionaryID)
	if err != nil {
		return "", err
	}
	req, err := decode[schema.NewGameRequest](request)
	if err != nil {
		return "", err
	}
	preset := req.Preset
	if preset == "" {
		preset = board.DefaultPreset
	}
	layout, err := board.Preset(preset)
	if err != nil {
		return "", fmt.Errorf("unknown board preset %q", preset)
	}
	seats := make([]memstate.Seat, len(req.Seats))
	for i, s := range req.Seats {
		level := bot.Level(s.Bot)
		switch level {
		case "", bot.Easy, bot.Medium, bot.Hard, bot.Expert:
		default:
			return "", fmt.Errorf("unknown bot level %q", s.Bot)
		}
		seats[i] = memstate.Seat{Bot: level}
	}
	g, err := memstate.New(lang, layout, match.ModeOf(preset), seats, req.Seed)
	if err != nil {
		return "", err
	}
	return encode(g)
}

func decodeGame(state string) (*memstate.Game, error) {
	var g memstate.Game
	if err := json.Unmarshal([]byte(state), &g); err != nil {
		return nil, fmt.Errorf("invalid state: %w", err)
	}
	return &g, nil
}

// Play makes a move in an offline game. state is the state of the game,
// move a schema.MoveRequest, the result a schema.PlayResult.
func Play(dictionaryID, state, move string) (string, error) {
	lang, err := lookup(dictionaryID)
	if err != nil {
		return "", err
	}
	g, err := decodeGame(state)
	if err != nil {
		return "", err
	}
	req, err := decode[schema.MoveRequest](move)
	if err != nil {
		return "", err
	}
	input := rules.MoveInput{Type: match.MoveType(req.Type), Placements: toInputs(req.Placements)}
	for _, t := range req.Exchange {
		input.Exchange = append(input.Exchange, rules.TileInput{Letter: t.Letter, IsJoker: t.IsJoker})
	}
	m, err := g.Play(lang, req.PlayerID, input)
	if e, ok := moveError(err); ok {
		return encode(schema.PlayResult{State: g, Error: e})
	}
	if err != nil {
		return "", err
	}
	return encode(schema.PlayResult{State: g, Move: m})
}

// PreviewMove checks placements of the player on turn in an offline game.
// placements is a JSON array of schema.Placement, the result a schema.PreviewResult.
func PreviewMove(dictionaryID, state, placements string) (string, error) {
	lang, err := lookup(dictionaryID)
	if err != nil {
		return "", err
	}
	g, err := decodeGame(state)
	if err != nil {
		return "", err
	}
	ps, err := decode[[]schema.Placement](placements)
	if err != nil {
		return "", err
	}
	result, err := g.Preview(lang, toInputs(ps))
	if e, ok := moveError(err); ok {
		return encode(schema.PreviewResult{Words: []rules.Word{}, Error: e})
	}
	if err != nil {
		return "", err
	}
	return encode(schema.PreviewResult{Valid: true, Score: result.Score, Words: rules.WordsOf(result)})
}

// Assist returns the help for the player on turn in an offline game, as a
// schema.AssistResult. It errors when the game is not running.
func Assist(dictionaryID, state string) (string, error) {
	lang, err := lookup(dictionaryID)
	if err != nil {
		return "", err
	}
	g, err := decodeGame(state)
	if err != nil {
		return "", err
	}
	cur := g.CurrentPlayer()
	if cur == nil {
		return "", memstate.ErrGameNotInProgress
	}
	b, err := g.Board()
	if err != nil {
		return "", err
	}
	rack, err := tiles.DecodeRack(cur.Rack)
	if err != nil {
		return "", fmt.Errorf("invalid rack: %w", err)
	}
	r := assist.Evaluate(b, rack, lang)
	return encode(schema.AssistResult{HasMove: r.HasMove, BestScore: r.BestScore})
}

// BotMove decides the move of the bot on turn, with the same strategy as the
// bots of the server. The result is a schema.MoveRequest to pass to Play, or an
// empty string when no bot is on turn. seed makes the choice reproducible.
func BotMove(dictionaryID, state string, seed int64) (string, error) {
	lang, err := lookup(dictionaryID)
	if err != nil {
		return "", err
	}
	g, err := decodeGame(state)
	if err != nil {
		return "", err
	}
	turn, ok, err := g.BotTurn(lang)
	if err != nil {
		return "", err
	}
	if !ok {
		return "", nil
	}
	input := bot.Decide(turn, rand.New(rand.NewPCG(uint64(seed), uint64(seed)>>1^0x5eed))) //nolint:gosec // game randomness, not security
	req := schema.MoveRequest{PlayerID: g.CurrentPlayer().ID, Type: string(input.Type)}
	for _, p := range input.Placements {
		req.Placements = append(req.Placements, schema.Placement{Row: p.Row, Column: p.Column, Letter: p.Letter, IsJoker: p.IsJoker})
	}
	for _, t := range input.Exchange {
		req.Exchange = append(req.Exchange, schema.TileInput{Letter: t.Letter, IsJoker: t.IsJoker})
	}
	return encode(req)
}
