package game

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// racks returns the recorded rack of every move.
func (f *fixture) racks(gameID int64) []string {
	f.t.Helper()
	rows, err := f.st.ListMoves(f.ctx, gameID)
	if err != nil {
		f.t.Fatal(err)
	}
	racks := make([]string, len(rows))
	for i, r := range rows {
		racks[i] = r.Rack
	}
	return racks
}

func (f *fixture) play(userID, gameID int64, input MoveInput) {
	f.t.Helper()
	if err := f.svc.Play(f.ctx, userID, gameID, input); err != nil {
		f.t.Fatal(err)
	}
}

func TestAnalyzeMove(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, id := startDuel(f)
	stranger := f.user("stranger")
	mine, hers := word("HAUSNE*"), word("QQQQQQQ")
	f.setRack(id, me, mine)
	f.setRack(id, anna, hers)

	f.play(me, id, MoveInput{Type: match.MoveTypePlace, Placements: row(7, 7, "HAUS")})
	f.play(anna, id, MoveInput{Type: match.MoveTypeExchange, Exchange: []TileInput{{Letter: "Q"}}})
	third := word("ERNSTEN")
	f.setRack(id, me, third)
	f.play(me, id, MoveInput{Type: match.MoveTypePass})

	// Every move recorded the rack from before it.
	want := []string{mine.Encode(), hers.Encode(), third.Encode()}
	for i, got := range f.racks(id) {
		if got != want[i] {
			t.Errorf("rack of move %d = %q, want %q", i, got, want[i])
		}
	}

	// While the game runs nothing is told.
	if _, err := f.svc.AnalyzeMove(f.ctx, me, id, 0); !errors.Is(err, ErrNotFinished) {
		t.Fatalf("running game: %v", err)
	}
	v, err := f.svc.View(f.ctx, me, id)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range v.Moves() {
		if m.Analyzable {
			t.Fatalf("move of a running game must not be analyzable: %+v", m)
		}
	}

	f.play(anna, id, MoveInput{Type: match.MoveTypeForfeit})
	if v, err = f.svc.View(f.ctx, me, id); err != nil {
		t.Fatal(err)
	}
	moves := v.Moves()
	for i, want := range []bool{true, true, true, false} {
		if moves[i].Analyzable != want {
			t.Errorf("move %d analyzable = %v, want %v", i, moves[i].Analyzable, want)
		}
	}
	raw, err := json.Marshal(moves)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToLower(string(raw)), "rack") {
		t.Fatalf("the history must not carry racks: %s", raw)
	}

	a, err := f.svc.AnalyzeMove(f.ctx, anna, id, 0)
	if err != nil {
		t.Fatal(err)
	}
	if a.Rack.Encode() != mine.Encode() || a.Best == nil || a.Best.Score < moves[0].Score || len(a.Best.Words) == 0 || len(a.Best.Placements) == 0 {
		t.Fatalf("unexpected analysis %+v", a)
	}
	if again, err := f.svc.AnalyzeMove(f.ctx, me, id, 0); err != nil || again != a {
		t.Fatalf("the second answer must come from the cache: %v", err)
	}
	if a, err := f.svc.AnalyzeMove(f.ctx, me, id, 1); err != nil || a.Best != nil {
		t.Fatalf("no word fits a rack of Q: %+v %v", a, err)
	}
	// The third move was made with HAUS on the board.
	if a, err := f.svc.AnalyzeMove(f.ctx, me, id, 2); err != nil || a.Best == nil {
		t.Fatalf("a word fits next to HAUS: %+v %v", a, err)
	} else {
		for _, p := range a.Best.Placements {
			if p.Coordinate.Row == 7 && p.Coordinate.Column >= 7 && p.Coordinate.Column <= 10 {
				t.Fatalf("best move covers a tile of HAUS: %+v", p)
			}
		}
	}

	if _, err := f.svc.AnalyzeMove(f.ctx, me, id, 3); !errors.Is(err, ErrAnalysisUnavailable) {
		t.Errorf("forfeit: %v", err)
	}
	if _, err := f.svc.AnalyzeMove(f.ctx, me, id, 9); !errors.Is(err, ErrMoveNotFound) {
		t.Errorf("unknown turn: %v", err)
	}
	if _, err := f.svc.AnalyzeMove(f.ctx, stranger, id, 0); !errors.Is(err, ErrNotAPlayer) {
		t.Errorf("stranger: %v", err)
	}
}

func TestAnalyzeMoveWithoutRecordedRack(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, _, id := startDuel(f)
	// An empty rack is what the migration leaves for older moves.
	f.setRack(id, me, tiles.Rack{})
	f.play(me, id, MoveInput{Type: match.MoveTypeForfeit})
	v, err := f.svc.View(f.ctx, me, id)
	if err != nil {
		t.Fatal(err)
	}
	m := &move{}
	m.row.Type = string(match.MoveTypePlace)
	if v.st.analyzable(m) {
		t.Fatal("a move without a rack must not be analyzable")
	}
	m.row.Rack = word("HAUS").Encode()
	if !v.st.analyzable(m) {
		t.Fatal("a recorded move of a finished game must be analyzable")
	}
}

func TestAnalyzeMoveAfterGivingUp(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, anna, ben := f.user("markus"), f.user("anna"), f.user("ben")
	id, err := f.svc.Create(f.ctx, me, "de", "", []Opponent{{UserID: anna}, {UserID: ben}}, assist.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []int64{anna, ben} {
		if err := f.svc.Accept(f.ctx, u, id); err != nil {
			t.Fatal(err)
		}
	}
	f.play(me, id, MoveInput{Type: match.MoveTypePass})
	f.play(me, id, MoveInput{Type: match.MoveTypeForfeit})
	if _, err := f.svc.AnalyzeMove(f.ctx, me, id, 0); !errors.Is(err, ErrNotFinished) {
		t.Fatalf("the others still play: %v", err)
	}
}

func TestTimeoutRecordsRack(t *testing.T) {
	t.Parallel()
	f := newFixture(t, everyoneIsFriends{})
	me, _, id := startDuel(f)
	rack := word("HAUSNE*")
	f.setRack(id, me, rack)
	start := f.svc.now()
	f.svc.now = func() time.Time { return start.Add(TurnTimeout + time.Minute) }
	if _, err := f.svc.ForfeitOverdue(f.ctx); err != nil {
		t.Fatal(err)
	}
	if racks := f.racks(id); len(racks) != 1 || racks[0] != rack.Encode() {
		t.Fatalf("unexpected racks %q", racks)
	}
}
