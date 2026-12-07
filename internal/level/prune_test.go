package level

import (
	"context"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	pkglevel "github.com/SoWieMarkus/schmubble/pkg/level"
)

func TestPruneReplacedPositions(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	anna := storetest.User(t, st, "anna")
	ben := storetest.User(t, st, "ben")
	carl := storetest.User(t, st, "carl")
	dora := storetest.User(t, st, "dora")

	d, err := s.Get(ctx, anna.ID, "de", 1)
	if err != nil {
		t.Fatal(err)
	}
	best := solvedMoves(t, d)[0]
	// A move of level 2, which does not fit the board and rack of level 1:
	// what a score of a replaced position looks like.
	d2, err := s.Get(ctx, anna.ID, "de", 2)
	if err != nil {
		t.Fatal(err)
	}
	foreign := solvedMoves(t, d2)[0]

	now := time.Now().UTC()
	put := func(userID int64, level int, positionID string, placements []board.TilePlacement) {
		t.Helper()
		if _, err := st.RecordLevelScore(ctx, store.RecordLevelScoreParams{
			UserID: userID, Language: "de", Level: int64(level), PositionID: positionID, Score: 30,
			Placements: board.EncodeTilePlacements(placements), Now: now, PlayedAt: now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	put(anna.ID, 1, "", best.Placements)          // legacy, fits: kept
	put(ben.ID, 1, "", foreign.Placements)        // legacy, does not fit: dropped
	put(carl.ID, 1, "0000000000000000", nil)      // replaced position: dropped
	put(dora.ID, 1, d.Level.PositionID, nil)      // current position: untouched
	put(dora.ID, 100000, "0000000000000000", nil) // unpublished level: untouched

	kept, dropped, err := s.Prune(ctx)
	if err != nil || kept != 1 || dropped != 2 {
		t.Fatalf("prune: kept %d, dropped %d, %v", kept, dropped, err)
	}
	if sc, err := NewRepository(st).Get(ctx, anna.ID, "de", 1); err != nil || sc == nil || sc.PositionID != d.Level.PositionID {
		t.Fatalf("anna keeps her score with the current position: %+v, %v", sc, err)
	}
	for _, u := range []int64{ben.ID, carl.ID} {
		if sc, err := NewRepository(st).Get(ctx, u, "de", 1); err != nil || sc != nil {
			t.Fatalf("user %d: score of a replaced position survived: %+v, %v", u, sc, err)
		}
	}
	if sc, err := NewRepository(st).Get(ctx, dora.ID, "de", 100000); err != nil || sc == nil {
		t.Fatalf("a score of an unpublished level is left alone: %+v, %v", sc, err)
	}

	// Nothing is left to do on the next start.
	if kept, dropped, err := s.Prune(ctx); err != nil || kept != 0 || dropped != 0 {
		t.Fatalf("second prune: kept %d, dropped %d, %v", kept, dropped, err)
	}
}

func TestRecordOnNewPositionStartsOver(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	anna := storetest.User(t, st, "anna")

	d, err := s.Get(ctx, anna.ID, "de", 1)
	if err != nil {
		t.Fatal(err)
	}
	moves := solvedMoves(t, d)
	worst := moves[len(moves)-1]

	// A champion score of the old position, paid out already.
	now := time.Now().UTC()
	if _, err := st.RecordLevelScore(ctx, store.RecordLevelScoreParams{
		UserID: anna.ID, Language: "de", Level: 1, PositionID: "0000000000000000", Score: 999,
		Placements: board.EncodeTilePlacements(nil), Now: now, PlayedAt: now,
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SetLevelScoreRewardedMedal(ctx, store.SetLevelScoreRewardedMedalParams{
		RewardedMedal: new(string(pkglevel.MedalChampion)), UserID: anna.ID, Language: "de", Level: 1,
	}); err != nil {
		t.Fatal(err)
	}

	a, err := s.Submit(ctx, anna.ID, "de", 1, inputOf(worst))
	if err != nil {
		t.Fatal(err)
	}
	if a.Best.Score != worst.Score || a.Best.Attempts != 1 || a.Best.PositionID != d.Level.PositionID {
		t.Fatalf("best after the first move on the new position: %+v", a.Best)
	}
	if want := d.Level.Thresholds.Medal(worst.Score).XP(); a.XPEarned != want {
		t.Fatalf("earned %d xp, want %d: the new position pays its medals again", a.XPEarned, want)
	}
}

func TestLevelsHavePositions(t *testing.T) {
	t.Parallel()
	for _, code := range languages.LevelLanguages() {
		for _, l := range languages.Levels(code) {
			if l.PositionID == "" {
				t.Fatalf("%s level %d has no position id", code, l.Number)
			}
		}
	}
}
