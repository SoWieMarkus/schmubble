package game

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/progress"
)

func (f *fixture) xpOf(userID int64) int {
	f.t.Helper()
	xp, err := f.st.GetUserXP(f.ctx, userID)
	if err != nil {
		f.t.Fatal(err)
	}
	return int(xp)
}

func xpEarned(p PlayerResponse) int {
	if p.XPEarned == nil {
		return -1
	}
	return *p.XPEarned
}

func TestCompletedGamePaysXP(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, id := startDuel(f)

	if g := f.view(me, id); g.Players[0].XPEarned != nil {
		t.Fatalf("no xp before the game is completed: %+v", g.Players[0])
	}
	if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypeForfeit}); err != nil {
		t.Fatal(err)
	}

	win := progress.FinishXP + progress.WinHumanXP
	g := f.view(anna, id)
	if xpEarned(g.Players[0]) != 0 || xpEarned(g.Players[1]) != win {
		t.Fatalf("markus gave up, anna won: %d, %d", xpEarned(g.Players[0]), xpEarned(g.Players[1]))
	}
	if f.xpOf(me) != 0 || f.xpOf(anna) != win {
		t.Fatalf("balances %d, %d", f.xpOf(me), f.xpOf(anna))
	}

	// Paying out again does nothing.
	if n, err := f.svc.BackfillXP(f.ctx); err != nil || n != 0 {
		t.Fatalf("backfill: %d, %v", n, err)
	}
	if f.xpOf(anna) != win {
		t.Fatalf("paid twice: %d", f.xpOf(anna))
	}
}

func TestAssistsHalveXP(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna := f.user("markus"), f.user("anna")
	id, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: anna}}, assist.Options{NoMove: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Accept(f.ctx, anna, id); err != nil {
		t.Fatal(err)
	}
	if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypeForfeit}); err != nil {
		t.Fatal(err)
	}
	if want := (progress.FinishXP + progress.WinHumanXP) / 2; f.xpOf(anna) != want {
		t.Fatalf("anna: %d, want %d", f.xpOf(anna), want)
	}
}

// Games completed before XP existed are paid out by BackfillXP.
func TestBackfillXP(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, id := startDuel(f)

	// Complete the game behind the back of the service, as an old game.
	g, err := f.st.GetGame(f.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	now := f.svc.now()
	if _, err := f.st.UpdateGame(f.ctx, store.UpdateGameParams{
		ID: g.ID, Version: g.Version, Bag: g.Bag, State: string(match.GameStateCompleted),
		CurrentTurnOrder: g.CurrentTurnOrder, StartedAt: g.StartedAt, FinishedAt: &now, Now: now,
	}); err != nil {
		t.Fatal(err)
	}
	rows, err := f.st.ListGamePlayers(f.ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if *row.UserID == me {
			row.Won = 1
		}
		if err := f.st.UpdateGamePlayer(f.ctx, store.UpdateGamePlayerParams{
			ID: row.ID, InviteStatus: row.InviteStatus, Active: row.Active, TurnOrder: row.TurnOrder,
			Rack: row.Rack, Score: row.Score, FinalAdjustment: row.FinalAdjustment, Won: row.Won,
		}); err != nil {
			t.Fatal(err)
		}
	}

	n, err := f.svc.BackfillXP(f.ctx)
	if err != nil || n != 1 {
		t.Fatalf("backfill: %d, %v", n, err)
	}
	if f.xpOf(me) != progress.FinishXP+progress.WinHumanXP || f.xpOf(anna) != progress.FinishXP {
		t.Fatalf("balances %d, %d", f.xpOf(me), f.xpOf(anna))
	}
	if n, err := f.svc.BackfillXP(f.ctx); err != nil || n != 0 {
		t.Fatalf("second backfill: %d, %v", n, err)
	}
}
