package level

import (
	"errors"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/engine"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
)

func TestMedal(t *testing.T) {
	th := Thresholds{Bronze: 10, Silver: 20, Gold: 30, Champion: 40}
	cases := map[int]Medal{
		0: MedalNone, 9: MedalNone, 10: MedalBronze, 19: MedalBronze, 20: MedalSilver,
		30: MedalGold, 39: MedalGold, 40: MedalChampion, 99: MedalChampion,
	}
	for score, want := range cases {
		if got := th.Medal(score); got != want {
			t.Errorf("score %d: got %s, want %s", score, got, want)
		}
	}
}

func TestRate(t *testing.T) {
	opts := DefaultOptions()
	opts.MinMoves = 10
	opts.MinDistinctScores = 5
	opts.MinBestScore = 10

	scores := []int{2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 15, 18, 20, 25, 30, 4, 4, 5, 6, 3, 2}
	th, err := Rate(scores, opts)
	if err != nil {
		t.Fatal(err)
	}
	if !th.Valid() || th.Champion != 30 {
		t.Fatalf("unexpected thresholds %+v", th)
	}

	if _, err := Rate(scores[:5], opts); !errors.Is(err, ErrRejected) {
		t.Fatalf("too few moves must be rejected, got %v", err)
	}
	// Bronze and silver both land on the many moves worth 5.
	same := []int{6, 7, 8, 9, 30}
	for range 20 {
		same = append(same, 5)
	}
	if _, err := Rate(same, opts); !errors.Is(err, ErrRejected) {
		t.Fatalf("equal thresholds must be rejected, got %v", err)
	}
}

func TestGenerate(t *testing.T) {
	if testing.Short() {
		t.Skip("solves several positions")
	}
	lang, err := languages.GetLanguage("de")
	if err != nil {
		t.Fatal(err)
	}
	opts := DefaultOptions()

	var lvl *Level
	var seed int64
	for seed = 1; seed < 50; seed++ {
		lvl, err = Generate(lang, opts, seed)
		if err == nil {
			break
		}
		if !errors.Is(err, ErrRejected) {
			t.Fatal(err)
		}
	}
	if lvl == nil {
		t.Fatal("no level accepted in 50 seeds")
	}

	again, err := Generate(lang, opts, seed)
	if err != nil {
		t.Fatal(err)
	}
	if *again != *lvl {
		t.Fatalf("the same seed must give the same level:\n%+v\n%+v", lvl, again)
	}

	b, rack, err := lvl.Position()
	if err != nil {
		t.Fatal(err)
	}
	if len(rack) != RackSize {
		t.Fatalf("expected a full rack, got %d tiles", len(rack))
	}
	moves := solver.NewSolver(b, lang).Solve(rack)
	if len(moves) != lvl.Moves {
		t.Fatalf("expected %d moves, solved %d", lvl.Moves, len(moves))
	}
	// The best move must be playable by the rules engine and reach champion.
	solver.SortBestFirst(moves)
	result, err := engine.NewProcessor(b, lang).Process(moves[0].Placements)
	if err != nil {
		t.Fatalf("best move rejected by the engine: %v", err)
	}
	if result.Score != lvl.Thresholds.Champion || lvl.Thresholds.Medal(result.Score) != MedalChampion {
		t.Fatalf("best move scores %d, champion needs %d", result.Score, lvl.Thresholds.Champion)
	}

	if lvl.DictionaryID == "" || lvl.DictionaryID != lang.DictionaryID {
		t.Fatalf("expected dictionary id %q, got %q", lang.DictionaryID, lvl.DictionaryID)
	}
	if lvl.PositionID != lvl.ComputePositionID() {
		t.Fatalf("position id %q does not match the position", lvl.PositionID)
	}

	t.Run("rerate with the same dictionary", func(t *testing.T) {
		same, err := Rerate(lang, *lvl, opts)
		if err != nil {
			t.Fatal(err)
		}
		if same != *lvl {
			t.Fatalf("rerating with the same dictionary must not change the level:\n%+v\n%+v", lvl, same)
		}
	})

	t.Run("rerate with a smaller dictionary", func(t *testing.T) {
		words, err := language.NewDAWG(result.MainWord.String())
		if err != nil {
			t.Fatal(err)
		}
		small := *lang
		small.Dictionary = words
		small.DictionaryID = "small"
		rerated, err := Rerate(&small, *lvl, opts)
		if err != nil {
			t.Fatal(err)
		}
		if !rerated.Legacy || rerated.DictionaryID != "small" || rerated.PositionID != lvl.PositionID {
			t.Fatalf("expected a legacy level with the new dictionary id, got %+v", rerated)
		}
		if rerated.Board != lvl.Board || rerated.Tiles != lvl.Tiles || rerated.Rack != lvl.Rack {
			t.Fatal("rerating must not change the position")
		}
		th := rerated.Thresholds
		if th.Champion > lvl.Thresholds.Champion || th.Bronze > th.Champion || th.Silver > th.Champion || th.Gold > th.Champion {
			t.Fatalf("thresholds must be capped to the best move, got %+v", th)
		}
	})
}
