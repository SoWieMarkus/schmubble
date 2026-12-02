package daily

import (
	"context"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
	pkgprogress "github.com/SoWieMarkus/schmubble/pkg/progress"
)

func TestDailyXPIsPaidOnceTheDayIsOver(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	today := day("2026-12-02")
	f := newFixture(t, today.Add(10*time.Hour))
	writeChallenge(t, f.dir, "de", today)
	writeChallenge(t, f.dir, "en", today)
	anna := storetest.User(t, f.st, "anna")
	ben := storetest.User(t, f.st, "ben")
	xpOf := func(userID int64) int {
		t.Helper()
		xp, err := f.st.GetUserXP(ctx, userID)
		if err != nil {
			t.Fatal(err)
		}
		return int(xp)
	}

	de, err := f.s.Get(ctx, anna.ID, "de", today)
	if err != nil {
		t.Fatal(err)
	}
	en, err := f.s.Get(ctx, anna.ID, "en", today)
	if err != nil {
		t.Fatal(err)
	}
	deMoves, enMoves := moves(t, de), moves(t, en)
	// Anna finds the best move in German and a weak one in English; ben a weak one in German.
	deBest, deWorst, enWorst := deMoves[0], deMoves[len(deMoves)-1], enMoves[len(enMoves)-1]
	if _, err := f.s.Submit(ctx, anna.ID, "de", today, inputOf(deBest.Placements)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Submit(ctx, anna.ID, "en", today, inputOf(enWorst.Placements)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Submit(ctx, ben.ID, "de", today, inputOf(deWorst.Placements)); err != nil {
		t.Fatal(err)
	}

	// While the day runs nothing is paid.
	if n, err := f.s.PayOut(ctx); err != nil || n != 0 {
		t.Fatalf("today pays nothing: %d %v", n, err)
	}
	if xpOf(anna.ID) != 0 {
		t.Fatalf("anna got xp before the day was over: %d", xpOf(anna.ID))
	}

	// The next day pays once per player, by the best language.
	f.clock.now = f.clock.now.Add(24 * time.Hour)
	if n, err := f.s.PayOut(ctx); err != nil || n != 2 {
		t.Fatalf("pay out: %d %v", n, err)
	}
	if got := xpOf(anna.ID); got != pkgprogress.DailyMaxXP {
		t.Fatalf("anna found the best move: got %d xp, want %d", got, pkgprogress.DailyMaxXP)
	}
	wantBen := pkgprogress.DailyXP(deWorst.Score, deBest.Score)
	if got := xpOf(ben.ID); got != wantBen {
		t.Fatalf("ben: got %d xp, want %d", got, wantBen)
	}
	if n, err := f.s.PayOut(ctx); err != nil || n != 0 {
		t.Fatalf("second pay out pays nothing: %d %v", n, err)
	}
	if err := f.s.PayOutUser(ctx, anna.ID); err != nil || xpOf(anna.ID) != pkgprogress.DailyMaxXP {
		t.Fatalf("paying a user again pays nothing: %d %v", xpOf(anna.ID), err)
	}

	// The overview shows the XP on the language that paid.
	o, err := f.s.Overview(ctx, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range o.Yesterday {
		want := 0
		if c.Language == "de" {
			want = pkgprogress.DailyMaxXP
		}
		if c.XPEarned != want {
			t.Errorf("yesterday %s: got %d xp, want %d", c.Language, c.XPEarned, want)
		}
	}
}

func TestOverviewPaysTheDaysThatAreOver(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	today := day("2026-12-02")
	f := newFixture(t, today.Add(10*time.Hour))
	writeChallenge(t, f.dir, "de", today)
	writeChallenge(t, f.dir, "de", today.AddDate(0, 0, 1))
	anna := storetest.User(t, f.st, "anna")
	d, err := f.s.Get(ctx, anna.ID, "de", today)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Submit(ctx, anna.ID, "de", today, inputOf(moves(t, d)[0].Placements)); err != nil {
		t.Fatal(err)
	}
	f.clock.now = f.clock.now.Add(24 * time.Hour)
	if _, err := f.s.Overview(ctx, anna.ID); err != nil {
		t.Fatal(err)
	}
	xp, err := f.st.GetUserXP(ctx, anna.ID)
	if err != nil || int(xp) != pkgprogress.DailyMaxXP {
		t.Fatalf("overview pays yesterday: %d %v", xp, err)
	}
}
