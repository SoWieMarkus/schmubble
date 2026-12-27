package game

import (
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/assist"
	"github.com/SoWieMarkus/schmubble/pkg/match"
	"github.com/SoWieMarkus/schmubble/pkg/progress"
)

// The board decides the mode, and with it the bag, the XP and whether the
// score counts as the best game.
func TestModeOfGame(t *testing.T) {
	t.Parallel()
	tests := []struct {
		board string
		mode  match.Mode
		tiles int
		width int
	}{
		{"", match.ModeClassic, 102, 15},
		{"diamond", match.ModeClassic, 102, 15},
		{"blitz", match.ModeBlitz, 51, 11},
		{"marathon", match.ModeMarathon, 204, 21},
	}
	for _, tt := range tests {
		t.Run(string(tt.mode)+tt.board, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, everyoneIsFriends{})
			me, anna := f.user("markus"), f.user("anna")
			id, err := f.svc.Create(f.ctx, me, "de", tt.board, []Opponent{{UserID: anna}}, assist.Options{})
			if err != nil {
				t.Fatal(err)
			}
			if g := f.view(anna, id); g.Mode != string(tt.mode) {
				t.Fatalf("an invitation shows mode %q, want %q", g.Mode, tt.mode)
			}
			if err := f.svc.Accept(f.ctx, anna, id); err != nil {
				t.Fatal(err)
			}
			g := f.view(me, id)
			if g.Mode != string(tt.mode) || g.Board.Width != tt.width || g.BagCount != tt.tiles-2*match.RackSize {
				t.Fatalf("got mode %s, width %d and %d tiles in the bag", g.Mode, g.Board.Width, g.BagCount)
			}

			f.setRack(id, me, word("HAUSNE*"))
			middle := tt.width / 2
			if err := f.svc.Play(f.ctx, me, id, MoveInput{Type: match.MoveTypePlace, Placements: row(middle, middle, "HAUS")}); err != nil {
				t.Fatal(err)
			}
			if err := f.svc.Play(f.ctx, anna, id, MoveInput{Type: match.MoveTypeForfeit}); err != nil {
				t.Fatal(err)
			}
			if got, want := f.xpOf(me), (progress.FinishXP+progress.WinHumanXP)*tt.mode.Percent()/100; got != want {
				t.Errorf("won %d xp, want %d", got, want)
			}
			stats, err := f.st.GetUserGameStats(f.ctx, &me)
			if err != nil {
				t.Fatal(err)
			}
			if stats.GamesFinished != 1 || stats.GamesWon != 1 {
				t.Errorf("every mode counts as a game: %+v", stats)
			}
			if counts := stats.BestGameScore > 0; counts != (tt.mode == match.ModeClassic) {
				t.Errorf("best game score %d in mode %s", stats.BestGameScore, tt.mode)
			}
		})
	}
}
