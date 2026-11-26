package level

import (
	"context"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	pkglevel "github.com/SoWieMarkus/schmubble/pkg/level"
)

func coinsOf(t *testing.T, st *store.Store, userID int64) int {
	t.Helper()
	coins, err := st.GetUserCoins(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return int(coins)
}

func TestCoinsForMedals(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	me := storetest.User(t, st, "anna")

	d, err := s.Get(ctx, me.ID, "de", 1)
	if err != nil {
		t.Fatal(err)
	}
	moves := solvedMoves(t, d)
	best, worst := moves[0], moves[len(moves)-1]
	worstCoins := d.Level.Thresholds.Medal(worst.Score).Coins()

	a, err := s.Submit(ctx, me.ID, "de", 1, inputOf(worst))
	if err != nil {
		t.Fatal(err)
	}
	if a.CoinsEarned != worstCoins || coinsOf(t, st, me.ID) != worstCoins {
		t.Fatalf("first move: earned %d, balance %d, want %d", a.CoinsEarned, coinsOf(t, st, me.ID), worstCoins)
	}

	// The champion move pays the difference only.
	a, err = s.Submit(ctx, me.ID, "de", 1, inputOf(best))
	if err != nil {
		t.Fatal(err)
	}
	if want := pkglevel.MedalChampion.Coins() - worstCoins; a.CoinsEarned != want {
		t.Fatalf("champion move: earned %d, want %d", a.CoinsEarned, want)
	}
	if coinsOf(t, st, me.ID) != pkglevel.MedalChampion.Coins() {
		t.Fatalf("balance %d, want %d", coinsOf(t, st, me.ID), pkglevel.MedalChampion.Coins())
	}

	// Playing the same or a weaker move again pays nothing.
	for _, m := range moves[:1] {
		if a, err := s.Submit(ctx, me.ID, "de", 1, inputOf(m)); err != nil || a.CoinsEarned != 0 {
			t.Fatalf("repeated move: %+v, %v", a, err)
		}
	}
	if a, err := s.Submit(ctx, me.ID, "de", 1, inputOf(worst)); err != nil || a.CoinsEarned != 0 {
		t.Fatalf("weaker move: %+v, %v", a, err)
	}
	if coinsOf(t, st, me.ID) != pkglevel.MedalChampion.Coins() {
		t.Fatalf("balance changed to %d", coinsOf(t, st, me.ID))
	}
}

func TestSyncPaysCoinsOnce(t *testing.T) {
	t.Parallel()
	f := newSyncFixture(t)
	at := syncNow.Add(-time.Hour)

	r := f.sync(t, f.attempt("phone-1", f.best, at))
	if r[0].CoinsEarned != pkglevel.MedalChampion.Coins() {
		t.Fatalf("first sync: %+v", r[0])
	}
	r = f.sync(t, f.attempt("phone-1", f.best, at), f.attempt("tablet-1", f.best, at))
	if r[0].Status != SyncDuplicate || r[0].CoinsEarned != 0 {
		t.Fatalf("duplicate: %+v", r[0])
	}
	if r[1].Status != SyncAccepted || r[1].CoinsEarned != 0 {
		t.Fatalf("same medal from another device: %+v", r[1])
	}
}

func TestBackfill(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	anna := storetest.User(t, st, "anna")
	ben := storetest.User(t, st, "ben")

	d, err := s.Get(ctx, anna.ID, "de", 1)
	if err != nil {
		t.Fatal(err)
	}
	moves := solvedMoves(t, d)
	now := time.Now().UTC()
	// Scores as they were stored before coins existed: never paid out.
	legacy := func(userID int64, level, score int) {
		t.Helper()
		if _, err := st.RecordLevelScore(ctx, store.RecordLevelScoreParams{
			UserID: userID, Language: "de", Level: int64(level), Score: int64(score),
			Placements: board.EncodeTilePlacements(nil), Now: now, PlayedAt: now,
		}); err != nil {
			t.Fatal(err)
		}
	}
	legacy(anna.ID, 1, moves[0].Score)
	legacy(ben.ID, 1, moves[len(moves)-1].Score)
	legacy(ben.ID, 100000, 50) // a level that is not published

	n, err := s.Backfill(ctx)
	if err != nil || n != 3 {
		t.Fatalf("backfill: %d, %v", n, err)
	}
	if got := coinsOf(t, st, anna.ID); got != pkglevel.MedalChampion.Coins() {
		t.Fatalf("anna: %d coins", got)
	}
	benCoins := d.Level.Thresholds.Medal(moves[len(moves)-1].Score).Coins()
	if got := coinsOf(t, st, ben.ID); got != benCoins {
		t.Fatalf("ben: %d coins, want %d", got, benCoins)
	}

	// A second run finds nothing, and playing again pays only the rest.
	if n, err := s.Backfill(ctx); err != nil || n != 0 {
		t.Fatalf("second backfill: %d, %v", n, err)
	}
	a, err := s.Submit(ctx, ben.ID, "de", 1, inputOf(moves[0]))
	if err != nil {
		t.Fatal(err)
	}
	if a.CoinsEarned != pkglevel.MedalChampion.Coins()-benCoins {
		t.Fatalf("after backfill: earned %d", a.CoinsEarned)
	}
}
