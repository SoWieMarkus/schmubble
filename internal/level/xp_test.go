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

func xpOf(t *testing.T, st *store.Store, userID int64) int {
	t.Helper()
	xp, err := st.GetUserXP(context.Background(), userID)
	if err != nil {
		t.Fatal(err)
	}
	return int(xp)
}

func TestXPForMedals(t *testing.T) {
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
	worstXP := d.Level.Thresholds.Medal(worst.Score).XP()

	a, err := s.Submit(ctx, me.ID, "de", 1, inputOf(worst))
	if err != nil {
		t.Fatal(err)
	}
	if a.XPEarned != worstXP || xpOf(t, st, me.ID) != worstXP {
		t.Fatalf("first move: earned %d, balance %d, want %d", a.XPEarned, xpOf(t, st, me.ID), worstXP)
	}

	// The champion move pays the difference only.
	a, err = s.Submit(ctx, me.ID, "de", 1, inputOf(best))
	if err != nil {
		t.Fatal(err)
	}
	if want := pkglevel.MedalChampion.XP() - worstXP; a.XPEarned != want {
		t.Fatalf("champion move: earned %d, want %d", a.XPEarned, want)
	}
	if xpOf(t, st, me.ID) != pkglevel.MedalChampion.XP() {
		t.Fatalf("balance %d, want %d", xpOf(t, st, me.ID), pkglevel.MedalChampion.XP())
	}

	// Playing the same or a weaker move again pays nothing.
	for _, m := range moves[:1] {
		if a, err := s.Submit(ctx, me.ID, "de", 1, inputOf(m)); err != nil || a.XPEarned != 0 {
			t.Fatalf("repeated move: %+v, %v", a, err)
		}
	}
	if a, err := s.Submit(ctx, me.ID, "de", 1, inputOf(worst)); err != nil || a.XPEarned != 0 {
		t.Fatalf("weaker move: %+v, %v", a, err)
	}
	if xpOf(t, st, me.ID) != pkglevel.MedalChampion.XP() {
		t.Fatalf("balance changed to %d", xpOf(t, st, me.ID))
	}
}

func TestSyncPaysXPOnce(t *testing.T) {
	t.Parallel()
	f := newSyncFixture(t)
	at := syncNow.Add(-time.Hour)

	r := f.sync(t, f.attempt("phone-1", f.best, at))
	if r[0].XPEarned != pkglevel.MedalChampion.XP() {
		t.Fatalf("first sync: %+v", r[0])
	}
	r = f.sync(t, f.attempt("phone-1", f.best, at), f.attempt("tablet-1", f.best, at))
	if r[0].Status != SyncDuplicate || r[0].XPEarned != 0 {
		t.Fatalf("duplicate: %+v", r[0])
	}
	if r[1].Status != SyncAccepted || r[1].XPEarned != 0 {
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
	// Scores as they were stored before XP existed: never paid out.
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
	if got := xpOf(t, st, anna.ID); got != pkglevel.MedalChampion.XP() {
		t.Fatalf("anna: %d xp", got)
	}
	benXP := d.Level.Thresholds.Medal(moves[len(moves)-1].Score).XP()
	if got := xpOf(t, st, ben.ID); got != benXP {
		t.Fatalf("ben: %d xp, want %d", got, benXP)
	}

	// A second run finds nothing, and playing again pays only the rest.
	if n, err := s.Backfill(ctx); err != nil || n != 0 {
		t.Fatalf("second backfill: %d, %v", n, err)
	}
	a, err := s.Submit(ctx, ben.ID, "de", 1, inputOf(moves[0]))
	if err != nil {
		t.Fatal(err)
	}
	if a.XPEarned != pkglevel.MedalChampion.XP()-benXP {
		t.Fatalf("after backfill: earned %d", a.XPEarned)
	}
}
