package core

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/mobile/core/schema"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/match/memstate"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// load loads a language the way the app does: from the files of /content.
func load(t testing.TB, code language.Code) string {
	t.Helper()
	meta, err := languages.Meta(code)
	if err != nil {
		t.Fatal(err)
	}
	dict, err := languages.Dictionary(code)
	if err != nil {
		t.Fatal(err)
	}
	id, err := LoadLanguage(meta, dict)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func levelPosition(t testing.TB, code string, number int) schema.PositionRequest {
	t.Helper()
	l, err := languages.Level(code, number)
	if err != nil {
		t.Fatal(err)
	}
	return schema.PositionRequest{Board: l.Board, Tiles: l.Tiles, Rack: l.Rack}
}

// call decodes the result of an API call: call[T](t)(Solve(...)).
func call[T any](t testing.TB) func(raw string, err error) T {
	return func(raw string, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		var v T
		if err := json.Unmarshal([]byte(raw), &v); err != nil {
			t.Fatalf("decode %s: %v", raw, err)
		}
		return v
	}
}

func request(t testing.TB, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func TestLoadLanguage(t *testing.T) {
	for _, code := range []language.Code{language.EN, language.DE} {
		id := load(t, code)
		current, err := languages.GetLanguage(code)
		if err != nil {
			t.Fatal(err)
		}
		if id != current.DictionaryID || !IsLoaded(id) {
			t.Fatalf("%s: expected dictionary id %s, got %s", code, current.DictionaryID, id)
		}
		if again := load(t, code); again != id {
			t.Fatalf("%s: loading again must give the same id", code)
		}
	}
	if _, err := LoadLanguage([]byte(`{}`), nil); err == nil {
		t.Fatal("expected an error for broken files")
	}
	if _, err := Preview("0000000000000000", `{}`); !errors.Is(err, errUnknownDictionary) {
		t.Fatalf("expected an unknown dictionary, got %v", err)
	}
	if CoreVersion() != Version {
		t.Fatal("CoreVersion must return Version")
	}
}

func TestSolveAndPreviewLevel(t *testing.T) {
	id := load(t, language.DE)
	l, err := languages.Level("de", 1)
	if err != nil {
		t.Fatal(err)
	}
	pos := levelPosition(t, "de", 1)

	all := call[[]schema.SolvedMove](t)(Solve(id, request(t, schema.SolveRequest{PositionRequest: pos})))
	if len(all) != l.Moves {
		t.Fatalf("expected %d moves like the level file, got %d", l.Moves, len(all))
	}
	for i := 1; i < len(all); i++ {
		if all[i].Score > all[i-1].Score {
			t.Fatal("moves must be sorted best first")
		}
	}
	if all[0].Score != l.Thresholds.Champion || len(all[0].Words) == 0 {
		t.Fatalf("the best move must reach champion with its words, got %+v", all[0])
	}
	top := call[[]schema.SolvedMove](t)(Solve(id, request(t, schema.SolveRequest{PositionRequest: pos, Limit: 3})))
	if len(top) != 3 || top[0].Score != all[0].Score {
		t.Fatalf("expected the top 3 moves, got %d", len(top))
	}

	p := call[schema.PreviewResult](t)(Preview(id, request(t, schema.PreviewRequest{PositionRequest: pos, Placements: all[0].Placements})))
	if !p.Valid || p.Score != all[0].Score || p.Error != nil {
		t.Fatalf("preview of the best move: %+v", p)
	}
	p = call[schema.PreviewResult](t)(Preview(id, request(t, schema.PreviewRequest{PositionRequest: pos, Placements: []schema.Placement{{Row: 0, Column: 0, Letter: "ß"}}})))
	if p.Valid || p.Error == nil || p.Error.Code != rules.CodeUnknownLetter {
		t.Fatalf("expected unknown_letter, got %+v", p)
	}

	if _, err := Preview(id, `not json`); err == nil {
		t.Fatal("expected an error for malformed input")
	}
	if _, err := Solve(id, request(t, schema.SolveRequest{PositionRequest: schema.PositionRequest{Board: "", Rack: pos.Rack}})); err == nil {
		t.Fatal("expected an error for a missing board")
	}
}

// TestOfflineBotGame plays a whole game through the JSON API, like the app:
// bots only, the state passes through JSON on every move.
func TestOfflineBotGame(t *testing.T) {
	for _, code := range []language.Code{language.EN, language.DE} {
		t.Run(string(code), func(t *testing.T) {
			id := load(t, code)
			state, err := NewGame(id, request(t, schema.NewGameRequest{Seats: []schema.Seat{{Bot: "hard"}, {Bot: "medium"}, {Bot: "easy"}}, Seed: 7}))
			if err != nil {
				t.Fatal(err)
			}
			for turn := 0; ; turn++ {
				if turn > 400 {
					t.Fatal("game did not end after 400 turns")
				}
				move, err := BotMove(id, state, int64(turn))
				if err != nil {
					t.Fatal(err)
				}
				if move == "" {
					break
				}
				res := call[schema.PlayResult](t)(Play(id, state, move))
				if res.Error != nil {
					t.Fatalf("bot move rejected: %+v (%s)", res.Error, move)
				}
				state = request(t, res.State)
			}
			g := call[memstate.Game](t)(state, nil)
			if g.State != match.GameStateCompleted {
				t.Fatalf("expected a completed game, got %s", g.State)
			}
		})
	}
}

func TestBoardPresets(t *testing.T) {
	presets := call[[]schema.BoardPreset](t)(BoardPresets())
	if len(presets) < 2 || presets[0].Name != "default" || presets[0].Layout == "" {
		t.Fatalf("unexpected presets %+v", presets)
	}
	modes := map[string]string{}
	for _, p := range presets {
		modes[p.Name] = p.Mode
	}
	if modes["default"] != "classic" || modes["blitz"] != "blitz" || modes["marathon"] != "marathon" {
		t.Fatalf("unexpected modes %v", modes)
	}
}

func TestAssist(t *testing.T) {
	id := load(t, language.EN)
	state, err := NewGame(id, request(t, schema.NewGameRequest{Seats: []schema.Seat{{}, {Bot: "easy"}}, Seed: 1}))
	if err != nil {
		t.Fatal(err)
	}
	g := call[memstate.Game](t)(state, nil)

	got := call[schema.AssistResult](t)(Assist(id, state))
	moves := call[[]schema.SolvedMove](t)(Solve(id, request(t, schema.SolveRequest{
		PositionRequest: schema.PositionRequest{Board: g.Layout, Rack: g.Players[0].Rack},
		Limit:           1,
	})))
	if len(moves) == 0 || !got.HasMove || got.BestScore != moves[0].Score {
		t.Fatalf("expected the best score of Solve %+v, got %+v", moves, got)
	}

	g.Players[0].Rack = tiles.Rack{tiles.NewTile('Q', 10), tiles.NewTile('Q', 10), tiles.NewTile('Q', 10)}.Encode()
	got = call[schema.AssistResult](t)(Assist(id, request(t, g)))
	if got.HasMove || got.BestScore != 0 {
		t.Fatalf("expected no move with a rack of Qs, got %+v", got)
	}

	g.State = match.GameStateCompleted
	if _, err := Assist(id, request(t, g)); err == nil {
		t.Fatal("expected an error for a finished game")
	}
}

func TestPlayRejections(t *testing.T) {
	id := load(t, language.EN)
	if _, err := NewGame(id, request(t, schema.NewGameRequest{Seats: []schema.Seat{{}, {Bot: "grandmaster"}}})); err == nil {
		t.Fatal("expected an error for an unknown bot level")
	}
	if _, err := NewGame(id, request(t, schema.NewGameRequest{Preset: "nope", Seats: []schema.Seat{{}, {Bot: "easy"}}})); err == nil {
		t.Fatal("expected an error for an unknown preset")
	}
	state, err := NewGame(id, request(t, schema.NewGameRequest{Seats: []schema.Seat{{}, {Bot: "easy"}}, Seed: 1}))
	if err != nil {
		t.Fatal(err)
	}

	if move, err := BotMove(id, state, 1); err != nil || move != "" {
		t.Fatalf("the human is on turn, expected no bot move, got %q, %v", move, err)
	}
	for _, tt := range []struct {
		move schema.MoveRequest
		code string
	}{
		{schema.MoveRequest{PlayerID: 2, Type: "pass"}, CodeNotYourTurn},
		{schema.MoveRequest{PlayerID: 9, Type: "pass"}, CodeUnknownPlayer},
		{schema.MoveRequest{PlayerID: 1, Type: "dance"}, CodeUnknownMoveType},
		{schema.MoveRequest{PlayerID: 1, Type: "exchange"}, CodeNoTilesToExchange},
		{schema.MoveRequest{PlayerID: 1, Type: "place", Placements: []schema.Placement{{Row: 7, Column: 7, Letter: "1"}}}, rules.CodeUnknownLetter},
	} {
		res := call[schema.PlayResult](t)(Play(id, state, request(t, tt.move)))
		if res.Error == nil || res.Error.Code != tt.code || res.Move != nil {
			t.Errorf("%+v: expected %s, got %+v", tt.move, tt.code, res.Error)
		}
		if request(t, res.State) != state {
			t.Errorf("%+v: a rejected move must not change the game", tt.move)
		}
	}

	// The human previews and passes, then the bot is on turn.
	p := call[schema.PreviewResult](t)(PreviewMove(id, state, `[{"row":0,"column":0,"letter":"A"}]`))
	if p.Valid || p.Error == nil {
		t.Fatalf("expected an invalid preview, got %+v", p)
	}
	res := call[schema.PlayResult](t)(Play(id, state, request(t, schema.MoveRequest{PlayerID: 1, Type: "pass"})))
	if res.Error != nil || res.Move == nil || res.Move.Type != match.MoveTypePass {
		t.Fatalf("pass: %+v", res)
	}
	if move, err := BotMove(id, request(t, res.State), 1); err != nil || move == "" {
		t.Fatalf("expected a bot move, got %q, %v", move, err)
	}
}

// BenchmarkSolveJokers solves a level position with zero, one and two
// jokers on the rack. Two jokers are the slowest case the apps meet.
func BenchmarkSolveJokers(b *testing.B) {
	id := load(b, language.DE)
	for jokers := range 3 {
		b.Run(string(rune('0'+jokers)), func(b *testing.B) {
			pos := levelPosition(b, "de", 1)
			rack, err := tiles.DecodeRack(pos.Rack)
			if err != nil {
				b.Fatal(err)
			}
			for i := range jokers {
				rack[i] = tiles.Joker()
			}
			pos.Rack = rack.Encode()
			req := request(b, schema.SolveRequest{PositionRequest: pos, Limit: 1})
			for b.Loop() {
				if _, err := Solve(id, req); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
