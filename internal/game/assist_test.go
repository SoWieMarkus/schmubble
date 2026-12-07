package game

import (
	"errors"
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/assist"
)

func TestAssist(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna := f.user("markus"), f.user("anna")

	id, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: anna}}, assist.Options{MoveRating: true, NoMove: true})
	if err != nil {
		t.Fatal(err)
	}
	if g := f.view(anna, id); !g.Assists.MoveRating || !g.Assists.NoMove {
		t.Fatalf("invited players must see the assists, got %+v", g.Assists)
	}
	if _, err := f.svc.Assist(f.ctx, me, id); !errors.Is(err, ErrNotInProgress) {
		t.Fatalf("assist before start: %v", err)
	}
	if err := f.svc.Accept(f.ctx, anna, id); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Assist(f.ctx, anna, id); !errors.Is(err, ErrNotYourTurn) {
		t.Fatalf("assist on the turn of another player: %v", err)
	}
	if _, err := f.svc.Assist(f.ctx, f.user("stranger"), id); !errors.Is(err, ErrNotAPlayer) {
		t.Fatalf("assist for a stranger: %v", err)
	}

	f.setRack(id, me, word("HAUSENX"))
	got, err := f.svc.Assist(f.ctx, me, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.HasMove == nil || !*got.HasMove || got.BestScore == nil || *got.BestScore <= 0 {
		t.Fatalf("expected a move with a score, got %+v", got)
	}
	if p, err := f.svc.Preview(f.ctx, me, id, row(7, 7, "HAUS")); err != nil || !p.Valid || p.Score > *got.BestScore {
		t.Fatalf("HAUS must score at most the best move %d: %+v, %v", *got.BestScore, p, err)
	}

	// Setting the rack does not change the version, so start from a fresh
	// cache like a server that just restarted.
	f.svc.assists = newAssistCache()
	f.setRack(id, me, word("QQQQQQQ"))
	got, err = f.svc.Assist(f.ctx, me, id)
	if err != nil {
		t.Fatal(err)
	}
	if got.HasMove == nil || *got.HasMove || *got.BestScore != 0 {
		t.Fatalf("expected no move, got %+v", got)
	}
}

func TestAssistOnlyWhatWasChosen(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me := f.user("markus")

	off, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "bot-easy"}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Assist(f.ctx, me, off); !errors.Is(err, ErrAssistsOff) {
		t.Fatalf("assist without assists: %v", err)
	}
	if g := f.view(me, off); g.Assists.MoveRating || g.Assists.NoMove {
		t.Fatalf("assists must be off, got %+v", g.Assists)
	}

	noMove, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{Bot: "bot-easy"}}, assist.Options{NoMove: true})
	if err != nil {
		t.Fatal(err)
	}
	got, err := f.svc.Assist(f.ctx, me, noMove)
	if err != nil {
		t.Fatal(err)
	}
	if got.HasMove == nil || got.BestScore != nil {
		t.Fatalf("only the no move assist is on, got %+v", got)
	}
}
