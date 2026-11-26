package level

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/friend"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/meta"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
	"github.com/SoWieMarkus/schmubble/internal/user"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	pkglevel "github.com/SoWieMarkus/schmubble/pkg/level"
	"github.com/SoWieMarkus/schmubble/pkg/rules"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
)

// solvedMoves returns every legal move of level 1, best first.
func solvedMoves(t *testing.T, d *Detail) []solver.SolverResult {
	t.Helper()
	lang, err := languages.GetLanguage(language.DE)
	if err != nil {
		t.Fatal(err)
	}
	moves := solver.NewSolver(d.Board, lang).Solve(d.Rack)
	slices.SortStableFunc(moves, func(a, b solver.SolverResult) int { return cmp.Compare(b.Score, a.Score) })
	return moves
}

func inputOf(m solver.SolverResult) []game.PlacementInput {
	in := make([]game.PlacementInput, len(m.Placements))
	for i, p := range m.Placements {
		in[i] = game.PlacementInput{Row: p.Coordinate.Row, Column: p.Coordinate.Column, Letter: string(p.Tile.Letter), IsJoker: p.Tile.IsJoker}
	}
	return in
}

func TestPlayLevel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	me := storetest.User(t, st, "anna")

	d, err := s.Get(ctx, me.ID, "de", 1)
	if err != nil {
		t.Fatal(err)
	}
	if d.Best != nil {
		t.Fatal("a new player has no best move")
	}
	moves := solvedMoves(t, d)
	if len(moves) != d.Level.Moves {
		t.Fatalf("level says %d moves, solver finds %d", d.Level.Moves, len(moves))
	}
	best, worst := moves[0], moves[len(moves)-1]

	// Preview does not record anything.
	p, err := s.Preview(ctx, "de", 1, inputOf(best))
	if err != nil || !p.Valid || p.Score != best.Score {
		t.Fatalf("preview of the best move: %+v, %v", p, err)
	}

	a, err := s.Submit(ctx, me.ID, "de", 1, inputOf(worst))
	if err != nil {
		t.Fatal(err)
	}
	if !a.NewBest || a.Score != worst.Score || a.Best.Attempts != 1 {
		t.Fatalf("first attempt: %+v", a)
	}

	a, err = s.Submit(ctx, me.ID, "de", 1, inputOf(best))
	if err != nil {
		t.Fatal(err)
	}
	if !a.NewBest || a.Medal != pkglevel.MedalChampion || a.Best.Score != best.Score || a.Best.Attempts != 2 {
		t.Fatalf("best move: %+v", a)
	}

	// A weaker move counts as an attempt but keeps the best.
	a, err = s.Submit(ctx, me.ID, "de", 1, inputOf(worst))
	if err != nil {
		t.Fatal(err)
	}
	if a.NewBest || a.Best.Score != best.Score || a.Best.Medal != pkglevel.MedalChampion || a.Best.Attempts != 3 {
		t.Fatalf("weaker move after the best: %+v", a)
	}
	if len(a.Best.Placements) != len(best.Placements) {
		t.Fatalf("the stored move must be the best one, got %d tiles", len(a.Best.Placements))
	}

	// Invalid moves are rejected and not counted.
	_, err = s.Submit(ctx, me.ID, "de", 1, []game.PlacementInput{{Row: 0, Column: 0, Letter: "Q"}})
	var invalid *rules.InvalidMove
	if !errors.As(err, &invalid) {
		t.Fatalf("expected an invalid move, got %v", err)
	}

	list, err := s.List(ctx, me.ID, "de")
	if err != nil {
		t.Fatal(err)
	}
	if list[0].Best == nil || list[0].Best.Attempts != 3 || list[0].Best.Medal != pkglevel.MedalChampion {
		t.Fatalf("list must show the best move of level 1, got %+v", list[0].Best)
	}
	if list[1].Best != nil {
		t.Fatal("level 2 was not played")
	}

	// Scores belong to the player.
	other := storetest.User(t, st, "ben")
	if d, err := s.Get(ctx, other.ID, "de", 1); err != nil || d.Best != nil {
		t.Fatalf("another player must not see anna's best move: %+v, %v", d, err)
	}
}

func TestUnknownLevel(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	me := storetest.User(t, st, "anna")

	if _, err := s.Get(ctx, me.ID, "de", 100000); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected level not found, got %v", err)
	}
	if _, err := s.List(ctx, me.ID, "xx"); !errors.Is(err, meta.ErrLanguageNotFound) {
		t.Fatalf("expected language not found, got %v", err)
	}
	if _, err := s.Submit(ctx, me.ID, "xx", 1, nil); !errors.Is(err, meta.ErrLanguageNotFound) {
		t.Fatalf("expected language not found, got %v", err)
	}
}

func TestFriendsRanking(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	friends := friend.NewService(friend.NewRepository(st), metrics.New("test", nil))
	anna := user.FromStore(storetest.User(t, st, "anna"))
	ben := user.FromStore(storetest.User(t, st, "ben"))
	cleo := user.FromStore(storetest.User(t, st, "cleo"))
	dora := user.FromStore(storetest.User(t, st, "dora"))
	// anna and ben are friends, cleo only got a request, dora is a stranger.
	if _, err := friends.SendRequest(ctx, anna, "ben"); err != nil {
		t.Fatal(err)
	}
	if err := friends.Accept(ctx, ben, anna.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := friends.SendRequest(ctx, anna, "cleo"); err != nil {
		t.Fatal(err)
	}

	d, err := s.Get(ctx, anna.ID, "de", 1)
	if err != nil {
		t.Fatal(err)
	}
	moves := solvedMoves(t, d)
	best, worst := moves[0], moves[len(moves)-1]

	empty, err := s.Friends(ctx, anna.ID, "de", 1)
	if err != nil || len(empty) != 0 {
		t.Fatalf("nobody played yet: %+v, %v", empty, err)
	}

	for _, p := range []struct {
		id   int64
		move solver.SolverResult
	}{{anna.ID, worst}, {ben.ID, best}, {cleo.ID, best}, {dora.ID, best}} {
		if _, err := s.Submit(ctx, p.id, "de", 1, inputOf(p.move)); err != nil {
			t.Fatal(err)
		}
	}

	ranking, err := s.Friends(ctx, anna.ID, "de", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(ranking) != 2 {
		t.Fatalf("expected anna and ben only, got %+v", ranking)
	}
	if ranking[0].User.ID != ben.ID || ranking[0].Rank != 1 || ranking[0].Medal != pkglevel.MedalChampion || ranking[0].Me {
		t.Fatalf("ben must lead as champion: %+v", ranking[0])
	}
	if ranking[1].User.ID != anna.ID || ranking[1].Rank != 2 || !ranking[1].Me {
		t.Fatalf("anna must be second and marked as me: %+v", ranking[1])
	}

	// Equal scores share the rank.
	if _, err := s.Submit(ctx, anna.ID, "de", 1, inputOf(best)); err != nil {
		t.Fatal(err)
	}
	ranking, err = s.Friends(ctx, anna.ID, "de", 1)
	if err != nil {
		t.Fatal(err)
	}
	if ranking[0].Rank != 1 || ranking[1].Rank != 1 || ranking[0].User.ID != ben.ID {
		t.Fatalf("expected a shared first place, ben first as he was earlier: %+v", ranking)
	}

	if _, err := s.Friends(ctx, anna.ID, "de", 100000); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected level not found, got %v", err)
	}
}
