package game

import (
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/match"
)

func TestTakeWaitingTurns(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, id := startDuel(f)
	// Against bots only nobody is notified.
	if _, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "bot-easy"}}, assist.Options{}); err != nil {
		t.Fatal(err)
	}
	take := func() []WaitingTurn {
		t.Helper()
		turns, err := f.svc.TakeWaitingTurns(f.ctx, time.Minute)
		if err != nil {
			t.Fatal(err)
		}
		return turns
	}
	later := func(d time.Duration) {
		now := f.svc.now().Add(d)
		f.svc.now = func() time.Time { return now }
	}

	if got := take(); len(got) != 0 {
		t.Fatalf("nobody waited a minute yet: %+v", got)
	}
	later(2 * time.Minute)
	got := take()
	if len(got) != 1 || got[0].GameID != id || got[0].UserID != me || got[0].Last != nil {
		t.Fatalf("markus starts the game: %+v", got)
	}
	later(time.Hour)
	if got := take(); len(got) != 0 {
		t.Fatalf("a turn is returned once: %+v", got)
	}

	f.setRack(id, me, word("HAUSNE*"))
	if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypePlace, Placements: row(7, 7, "HAUS")}); err != nil {
		t.Fatal(err)
	}
	later(2 * time.Minute)
	got = take()
	if len(got) != 1 || got[0].UserID != anna || got[0].Last == nil {
		t.Fatalf("anna is on turn: %+v", got)
	}
	if want := (LastMove{Player: "markus", Type: match.MoveTypePlace, Word: "HAUS", Score: 10}); *got[0].Last != want {
		t.Fatalf("last move %+v, want %+v", *got[0].Last, want)
	}
}
