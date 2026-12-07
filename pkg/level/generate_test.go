package level_test

// TestGenerate lives outside the package: assets/languages, which supplies
// the dictionary, depends on package level.

import (
	"errors"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/engine"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/level"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
)

func TestGenerate(t *testing.T) {
	if testing.Short() {
		t.Skip("solves several positions")
	}
	lang, err := languages.GetLanguage("de")
	if err != nil {
		t.Fatal(err)
	}
	opts := level.DefaultOptions()

	var lvl *level.Level
	var seed int64
	for seed = 1; seed < 50; seed++ {
		lvl, err = level.Generate(lang, opts, seed)
		if err == nil {
			break
		}
		if !errors.Is(err, level.ErrRejected) {
			t.Fatal(err)
		}
	}
	if lvl == nil {
		t.Fatal("no level accepted in 50 seeds")
	}

	again, err := level.Generate(lang, opts, seed)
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
	if len(rack) != level.RackSize {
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
	if result.Score != lvl.Thresholds.Champion || lvl.Thresholds.Medal(result.Score) != level.MedalChampion {
		t.Fatalf("best move scores %d, champion needs %d", result.Score, lvl.Thresholds.Champion)
	}

	if lvl.DictionaryID == "" || lvl.DictionaryID != lang.DictionaryID {
		t.Fatalf("expected dictionary id %q, got %q", lang.DictionaryID, lvl.DictionaryID)
	}
	if lvl.PositionID != lvl.ComputePositionID() {
		t.Fatalf("position id %q does not match the position", lvl.PositionID)
	}

	t.Run("rerate with the same dictionary", func(t *testing.T) {
		same, err := level.Rerate(lang, *lvl, opts)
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
		rerated, err := level.Rerate(&small, *lvl, opts)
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
