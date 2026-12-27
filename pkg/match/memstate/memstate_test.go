package memstate_test

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/bot"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/match/memstate"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
)

func newGame(t *testing.T, code language.Code, seats ...memstate.Seat) (*memstate.Game, *language.Language) {
	t.Helper()
	lang, err := languages.GetLanguage(code)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := board.Default()
	if err != nil {
		t.Fatal(err)
	}
	g, err := memstate.New(lang, layout, match.ModeClassic, seats, 42)
	if err != nil {
		t.Fatal(err)
	}
	return g, lang
}

// roundTrip stores the game as JSON and loads it again, like a client does
// between moves.
func roundTrip(t *testing.T, g *memstate.Game) *memstate.Game {
	t.Helper()
	data, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	var loaded memstate.Game
	if err := json.Unmarshal(data, &loaded); err != nil {
		t.Fatal(err)
	}
	return &loaded
}

// TestBotsPlayWholeGame lets bots of every level play until the game ends.
// The state passes through JSON after every move.
func TestBotsPlayWholeGame(t *testing.T) {
	t.Parallel()
	for _, code := range []language.Code{language.EN, language.DE} {
		t.Run(string(code), func(t *testing.T) {
			t.Parallel()
			g, lang := newGame(t, code, memstate.Seat{Bot: bot.Hard}, memstate.Seat{Bot: bot.Medium}, memstate.Seat{Bot: bot.Easy})
			rng := rand.New(rand.NewPCG(1, 2))
			placed := 0
			for turn := 0; g.State == match.GameStateInProgress; turn++ {
				if turn > 400 {
					t.Fatal("game did not end after 400 turns")
				}
				bt, ok, err := g.BotTurn(lang)
				if err != nil || !ok {
					t.Fatalf("expected a bot on turn, got ok=%v err=%v", ok, err)
				}
				input := bot.Decide(bt, rng)
				rack := g.CurrentPlayer().Rack
				m, err := g.Play(lang, g.CurrentPlayer().ID, input)
				if err != nil {
					t.Fatalf("bot move rejected: %v (%+v)", err, input)
				}
				if m.Rack != rack {
					t.Fatalf("move recorded the rack %q, want the one before it %q", m.Rack, rack)
				}
				if m.Type == match.MoveTypePlace {
					placed++
					if m.Score <= 0 || len(m.Words) == 0 {
						t.Fatalf("place move without score or words: %+v", m)
					}
				}
				g = roundTrip(t, g)
			}
			if g.State != match.GameStateCompleted {
				t.Fatalf("expected a completed game, got %s", g.State)
			}
			winners := 0
			for _, p := range g.Players {
				if p.Won {
					winners++
				}
			}
			if winners == 0 || placed < 10 {
				t.Fatalf("expected winners and many words, got %d winners, %d placements", winners, placed)
			}
		})
	}
}

func TestInvalidMoveLeavesGameUnchanged(t *testing.T) {
	t.Parallel()
	g, lang := newGame(t, language.DE, memstate.Seat{}, memstate.Seat{Bot: bot.Hard})
	before, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}

	onTurn := g.CurrentPlayer().ID
	waiting := 3 - onTurn // player ids are 1 and 2

	_, err = g.Play(lang, onTurn, rules.MoveInput{Type: match.MoveTypePlace, Placements: []rules.PlacementInput{{Row: 0, Column: 0, Letter: "ß"}}})
	var invalid *rules.InvalidMove
	if !errors.As(err, &invalid) || invalid.Code != rules.CodeUnknownLetter {
		t.Fatalf("expected unknown_letter, got %v", err)
	}
	if _, err := g.Play(lang, waiting, rules.MoveInput{Type: match.MoveTypePass}); !errors.Is(err, memstate.ErrNotYourTurn) {
		t.Fatalf("expected not your turn, got %v", err)
	}
	if _, err := g.Play(lang, onTurn, rules.MoveInput{Type: match.MoveTypeExchange}); !errors.Is(err, rules.ErrNoTilesToExchange) {
		t.Fatalf("expected no tiles to exchange, got %v", err)
	}

	after, err := json.Marshal(g)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatal("a rejected move changed the game")
	}
}

// Games saved before racks were recorded go on.
func TestGameWithoutRecordedRacks(t *testing.T) {
	t.Parallel()
	g, lang := newGame(t, language.DE, memstate.Seat{}, memstate.Seat{})
	if _, err := g.Play(lang, g.CurrentPlayer().ID, rules.MoveInput{Type: match.MoveTypePass}); err != nil {
		t.Fatal(err)
	}
	g.Moves[0].Rack = ""
	g = roundTrip(t, g)
	rack := g.CurrentPlayer().Rack
	if _, err := g.Play(lang, g.CurrentPlayer().ID, rules.MoveInput{Type: match.MoveTypePass}); err != nil {
		t.Fatal(err)
	}
	if g.Moves[0].Rack != "" || g.Moves[1].Rack != rack {
		t.Fatalf("unexpected racks %q and %q", g.Moves[0].Rack, g.Moves[1].Rack)
	}
}

func TestForfeitEndsTwoPlayerGame(t *testing.T) {
	t.Parallel()
	g, lang := newGame(t, language.EN, memstate.Seat{}, memstate.Seat{Bot: bot.Easy})
	// The bot is not on turn, a forfeit is allowed anyway.
	if _, err := g.Play(lang, 2, rules.MoveInput{Type: match.MoveTypeForfeit}); err != nil {
		t.Fatal(err)
	}
	if g.State != match.GameStateCompleted || !g.Player(1).Won || g.Player(2).Active {
		t.Fatalf("expected the human to win after the forfeit, got %+v", g)
	}
}

func TestNewRejectsPlayerCount(t *testing.T) {
	t.Parallel()
	lang, err := languages.GetLanguage(language.EN)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := board.Default()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := memstate.New(lang, layout, match.ModeClassic, []memstate.Seat{{}}, 1); !errors.Is(err, memstate.ErrNotEnoughPlayers) {
		t.Fatalf("expected not enough players, got %v", err)
	}
	if _, err := memstate.New(lang, layout, match.ModeClassic, make([]memstate.Seat, 5), 1); !errors.Is(err, memstate.ErrTooManyPlayers) {
		t.Fatalf("expected too many players, got %v", err)
	}
}

func TestSameSeedSameGame(t *testing.T) {
	t.Parallel()
	for range 5 {
		a, _ := newGame(t, language.DE, memstate.Seat{}, memstate.Seat{Bot: bot.Hard})
		b, _ := newGame(t, language.DE, memstate.Seat{}, memstate.Seat{Bot: bot.Hard})
		if a.Bag != b.Bag || a.Players[0].Rack != b.Players[0].Rack {
			t.Fatal("the same seed must deal the same tiles")
		}
	}
}
