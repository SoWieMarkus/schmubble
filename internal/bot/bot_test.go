package bot

import (
	"context"
	"errors"
	"math/rand/v2"
	"strings"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

type noFriends struct{}

func (noFriends) AreFriends(context.Context, int64, int64) (bool, error) { return false, nil }

// humanTurn rebuilds what a human sees into a BotTurn, so the solver can
// play for the human as well.
func humanTurn(t *testing.T, g game.GameResponse) *game.BotTurn {
	t.Helper()
	b, err := board.FromString(strings.Join(g.Board.Layout, "\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tile := range g.Board.Tiles {
		placed := board.TilePlacement{
			Coordinate: board.Coordinate{Row: tile.Row, Column: tile.Column},
			Tile:       tiles.Tile{Letter: []rune(tile.Letter)[0], Score: tile.Score, IsJoker: tile.IsJoker},
		}
		if err := b.SetTile(placed); err != nil {
			t.Fatal(err)
		}
	}
	rack := tiles.Rack{}
	for _, tile := range g.Rack {
		if tile.IsJoker {
			rack = append(rack, tiles.Joker())
			continue
		}
		rack = append(rack, tiles.NewTile([]rune(tile.Letter)[0], tile.Score))
	}
	lang, err := languages.GetLanguage(language.Code(g.Language))
	if err != nil {
		t.Fatal(err)
	}
	return &game.BotTurn{Level: game.BotHard, Board: b, Rack: rack, Language: lang, BagCount: g.BagCount}
}

// TestFullGameAgainstBots plays whole games until they end: the human is
// played by the hard bot logic, the opponents by the worker.
func TestFullGameAgainstBots(t *testing.T) {
	t.Parallel()
	for _, lang := range []string{"en", "de"} {
		t.Run(lang, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			st := storetest.New(t)
			m := metrics.New("test", nil)
			games := game.NewService(st, noFriends{}, m)
			worker := NewWorker(games, m, Options{})
			me := storetest.User(t, st, "markus").ID

			id, err := games.Create(ctx, me, lang, "", []game.Opponent{{Bot: "bot-hard"}, {Bot: "bot-medium"}, {Bot: "bot-easy"}}, assist.Options{})
			if err != nil {
				t.Fatal(err)
			}
			rng := rand.New(rand.NewPCG(1, 2))
			slowest := time.Duration(0)
			for turn := 0; ; turn++ {
				if turn > 400 {
					t.Fatal("game did not end after 400 turns")
				}
				v, err := games.View(ctx, me, id)
				if err != nil {
					t.Fatal(err)
				}
				g := v.Response()
				if g.State != string(match.GameStateInProgress) {
					break
				}
				start := time.Now()
				if *g.CurrentPlayerID == g.MyPlayerID {
					input := Decide(humanTurn(t, g), rng)
					err := games.Play(ctx, me, id, input)
					var invalid *rules.InvalidMove
					if errors.As(err, &invalid) {
						t.Fatalf("solver move rejected: %v (%+v)", err, input)
					}
					if err != nil {
						t.Fatal(err)
					}
				} else if err := worker.PlayTurn(ctx, id); err != nil {
					t.Fatal(err)
				}
				slowest = max(slowest, time.Since(start))
			}

			v, err := games.View(ctx, me, id)
			if err != nil {
				t.Fatal(err)
			}
			g := v.Response()
			moves := v.Moves()
			winners, placed := 0, 0
			for _, p := range g.Players {
				if p.Won {
					winners++
				}
			}
			for _, mv := range moves {
				if mv.Type == "place" {
					placed++
				}
			}
			if g.State != string(match.GameStateCompleted) || winners == 0 || placed < 10 {
				t.Fatalf("expected a completed game with winners and many words, got %s, %d winners, %d placements", g.State, winners, placed)
			}
			t.Logf("%s: %d moves, %d placements, bag %d, slowest turn %v, scores %v", lang, len(moves), placed, g.BagCount, slowest, scores(g))
		})
	}
}

func scores(g game.GameResponse) []int {
	s := make([]int, len(g.Players))
	for i, p := range g.Players {
		s[i] = p.Score
	}
	return s
}
