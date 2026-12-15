package daily

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/internal/friend"
	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
	"github.com/SoWieMarkus/schmubble/internal/user"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	pkgdaily "github.com/SoWieMarkus/schmubble/pkg/daily"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
)

// example reads the committed example challenge of a language.
func example(t *testing.T, code string) pkgdaily.Challenge {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(file), "..", "..", "dev", "daily", code)
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) == 0 {
		t.Fatalf("no example challenge in %s: %v", dir, err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	c, err := pkgdaily.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// writeChallenge puts the example position of code into dir for day.
func writeChallenge(t *testing.T, dir, code string, day time.Time) pkgdaily.Challenge {
	t.Helper()
	c := example(t, code)
	c.Date = pkgdaily.FormatDate(day)
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	path := pkgdaily.Path(dir, code, day)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}
	return c
}

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

type fixture struct {
	st    *store.Store
	s     *Service
	clock *clock
	dir   string
}

func newFixture(t *testing.T, start time.Time) fixture {
	t.Helper()
	st := storetest.New(t)
	dir := t.TempDir()
	c := &clock{now: start}
	src := NewDirSource(dir)
	src.now = c.Now
	return fixture{st: st, s: NewService(NewRepository(st), src).WithClock(c.Now), clock: c, dir: dir}
}

func inputOf(placements []board.TilePlacement) []game.PlacementInput {
	in := make([]game.PlacementInput, len(placements))
	for i, p := range placements {
		in[i] = game.PlacementInput{Row: p.Coordinate.Row, Column: p.Coordinate.Column, Letter: string(p.Tile.Letter), IsJoker: p.Tile.IsJoker}
	}
	return in
}

// previewWords returns the words a move forms, main word first.
func previewWords(s *Service, code string, d time.Time, placements []board.TilePlacement) ([]string, error) {
	_, lang, b, rack, err := s.load(code, d)
	if err != nil {
		return nil, err
	}
	_, result, err := game.Evaluate(lang, b, rack, inputOf(placements))
	if err != nil {
		return nil, err
	}
	words := []string{}
	for _, w := range game.WordsOf(result) {
		words = append(words, w.Word)
	}
	return words, nil
}

func TestFoundBest(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ players, lower, want int }{
		{4, 3, 25},
		{4, 0, 100},
		{1000, 999, 1},
		{1000, 1, 99},
	} {
		got := foundBest(Standing{Players: c.players, Lower: c.lower})
		if got == nil || *got != c.want {
			t.Errorf("%d players, %d lower: got %v, want %d", c.players, c.lower, got, c.want)
		}
	}
	if got := foundBest(Standing{Players: 1}); got != nil {
		t.Errorf("only player: got %d, want nothing", *got)
	}
}

func TestRevealMoveUnreadable(t *testing.T) {
	t.Parallel()
	// A stored move that cannot be read must not break the ranking.
	placements, words := revealMove(nil, nil, nil, Score{Score: 12, Placements: "not a move"})
	if len(placements) != 0 || words == nil || len(words) != 0 {
		t.Fatalf("unreadable move: %v %v", placements, words)
	}
}

// moves solves the challenge of a detail, best first.
func moves(t *testing.T, d *Detail) []solver.SolverResult {
	t.Helper()
	lang, err := languages.GetLanguage(language.Code(d.Language))
	if err != nil {
		t.Fatal(err)
	}
	m := solver.NewSolver(d.Board, lang).Solve(d.Rack)
	solver.SortBestFirst(m)
	return m
}

func TestExampleChallengesAreSolved(t *testing.T) {
	t.Parallel()
	for _, code := range []string{"de", "en"} {
		c := example(t, code)
		lang, err := languages.GetLanguage(language.Code(code))
		if err != nil {
			t.Fatal(err)
		}
		b, rack, err := c.Position()
		if err != nil {
			t.Fatal(err)
		}
		all := solver.NewSolver(b, lang).Solve(rack)
		solver.SortBestFirst(all)
		if len(all) != c.Moves || all[0].Score != c.Solution.Score {
			t.Errorf("%s: file says %d moves best %d, solver finds %d best %d", code, c.Moves, c.Solution.Score, len(all), all[0].Score)
		}
		placements, _ := c.SolutionPlacements()
		if _, result, err := game.Evaluate(lang, b, rack, inputOf(placements)); err != nil || result.Score != c.Solution.Score {
			t.Errorf("%s: solution is not legal or scores differently: %v", code, err)
		}
	}
}

func TestPlayAndReveal(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	today := day("2026-12-02")
	f := newFixture(t, today.Add(10*time.Hour))
	for _, d := range []time.Time{today, today.AddDate(0, 0, 1)} {
		writeChallenge(t, f.dir, "de", d)
	}
	anna := storetest.User(t, f.st, "anna")
	ben := storetest.User(t, f.st, "ben")

	// Tomorrow does not exist yet.
	if _, err := f.s.Get(ctx, anna.ID, "de", today.AddDate(0, 0, 1)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("tomorrow: expected not found, got %v", err)
	}
	if _, err := f.s.Get(ctx, anna.ID, "en", today); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing file: expected not found, got %v", err)
	}

	d, err := f.s.Get(ctx, anna.ID, "de", today)
	if err != nil {
		t.Fatal(err)
	}
	if d.Revealed || d.Solution != nil || d.Result != nil || d.Best != nil {
		t.Fatalf("today reveals nothing: %+v", d)
	}
	if d.Event == nil || d.Event.Event.ID != "advent-2026" || d.Event.Day != 2 {
		t.Fatalf("Dec 2 is Advent #2, got %+v", d.Event)
	}
	all := moves(t, d)
	best, worst := all[0], all[len(all)-1]

	p, err := f.s.Preview(ctx, "de", today, inputOf(best.Placements))
	if err != nil || !p.Valid || p.Score != best.Score {
		t.Fatalf("preview: %+v %v", p, err)
	}
	a, err := f.s.Submit(ctx, anna.ID, "de", today, inputOf(worst.Placements))
	if err != nil || !a.NewBest || a.Score != worst.Score {
		t.Fatalf("first attempt: %+v %v", a, err)
	}
	a, err = f.s.Submit(ctx, anna.ID, "de", today, inputOf(best.Placements))
	if err != nil || !a.NewBest || a.Best.Score != best.Score || a.Best.Attempts != 2 {
		t.Fatalf("better attempt: %+v %v", a, err)
	}
	a, err = f.s.Submit(ctx, anna.ID, "de", today, inputOf(worst.Placements))
	if err != nil || a.NewBest || a.Best.Score != best.Score || a.Best.Attempts != 3 {
		t.Fatalf("worse attempt keeps the best: %+v %v", a, err)
	}
	if _, err := f.s.Submit(ctx, ben.ID, "de", today, inputOf(worst.Placements)); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.Friends(ctx, anna.ID, "de", today); !errors.Is(err, ErrNotRevealed) {
		t.Fatalf("friends today: expected not revealed, got %v", err)
	}
	if st, _ := f.s.StreakOf(ctx, anna.ID); st.Current != 1 || !st.PlayedToday {
		t.Fatalf("streak after playing: %+v", st)
	}

	// The next day the result is revealed and the challenge is closed.
	f.clock.now = f.clock.now.Add(24 * time.Hour)
	if _, err := f.s.Submit(ctx, anna.ID, "de", today, inputOf(best.Placements)); !errors.Is(err, ErrClosed) {
		t.Fatalf("yesterday: expected closed, got %v", err)
	}
	if _, err := f.s.Preview(ctx, "de", today, inputOf(best.Placements)); !errors.Is(err, ErrClosed) {
		t.Fatalf("preview of yesterday: expected closed, got %v", err)
	}
	d, err = f.s.Get(ctx, anna.ID, "de", today)
	if err != nil {
		t.Fatal(err)
	}
	if !d.Revealed || d.Solution == nil || d.Solution.Score != best.Score || d.Players != 2 {
		t.Fatalf("revealed challenge: %+v", d)
	}
	if d.Result == nil || d.Result.Rank != 1 || d.Result.BetterThan != 100 {
		t.Fatalf("anna beat ben: %+v", d.Result)
	}
	if d.Result.FoundBest == nil || *d.Result.FoundBest != 50 {
		t.Fatalf("one of two found the best move: %v", d.Result.FoundBest)
	}
	d, _ = f.s.Get(ctx, ben.ID, "de", today)
	if d.Result == nil || d.Result.Rank != 2 || d.Result.BetterThan != 0 {
		t.Fatalf("ben is second: %+v", d.Result)
	}
	if d.Result.FoundBest != nil {
		t.Fatalf("ben did not find the best move: %d", *d.Result.FoundBest)
	}

	// Friends only see each other once they are friends.
	ranking, err := f.s.Friends(ctx, anna.ID, "de", today)
	if err != nil || len(ranking) != 1 || !ranking[0].Me {
		t.Fatalf("ranking without friends: %+v %v", ranking, err)
	}
	fs := friend.NewService(friend.NewRepository(f.st), metrics.New("test", nil))
	if _, err := fs.SendRequest(ctx, user.FromStore(anna), "ben"); err != nil {
		t.Fatal(err)
	}
	if err := fs.Accept(ctx, user.FromStore(ben), anna.ID); err != nil {
		t.Fatal(err)
	}
	ranking, _ = f.s.Friends(ctx, anna.ID, "de", today)
	if len(ranking) != 2 || ranking[0].User.ID != anna.ID || ranking[1].Rank != 2 {
		t.Fatalf("ranking with friends: %+v", ranking)
	}
	// Everybody sees the words of the others and where they lie.
	for i, move := range []solver.SolverResult{best, worst} {
		p, err := previewWords(f.s, "de", today, move.Placements)
		if err != nil || len(p) == 0 {
			t.Fatalf("words of move %d: %v %v", i, p, err)
		}
		if !slices.Equal(ranking[i].Words, p) {
			t.Errorf("rank %d: words %v, want %v", i+1, ranking[i].Words, p)
		}
		if board.EncodeTilePlacements(ranking[i].Placements) != board.EncodeTilePlacements(move.Placements) {
			t.Errorf("rank %d: tiles %+v, want %+v", i+1, ranking[i].Placements, move.Placements)
		}
	}

	o, err := f.s.Overview(ctx, anna.ID)
	if err != nil {
		t.Fatal(err)
	}
	if pkgdaily.FormatDate(o.Today) != "2026-12-03" || len(o.Challenges) != 2 || len(o.Yesterday) != 2 {
		t.Fatalf("overview: %+v", o)
	}
	i := slices.IndexFunc(o.Yesterday, func(c Card) bool { return c.Language == "de" })
	if y := o.Yesterday[i]; y.Best == nil || y.Best.Score != best.Score || y.SolutionScore != best.Score {
		t.Fatalf("yesterday card: %+v", y)
	}
	if c := o.Challenges[i]; !c.Available || c.Best != nil || c.SolutionScore != 0 {
		t.Fatalf("today card hides the solution: %+v", c)
	}
	if o.Streak.Current != 1 || o.Streak.PlayedToday {
		t.Fatalf("streak the next day: %+v", o.Streak)
	}
	// Dec 1 has no challenge file, so it counts neither way.
	if len(o.Events) != 1 || o.Events[0].Status != EventActive || o.Events[0].Played != 1 || o.Events[0].Missed != 0 {
		t.Fatalf("advent progress: %+v", o.Events)
	}
}

func TestEventRewardsSkin(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	repo := NewRepository(st)
	anna := storetest.User(t, st, "anna")

	awarded, err := repo.Award(ctx, anna.ID, Reward{Kind: "skin", Name: "wood", Source: "event:test"}, time.Now())
	if err != nil || !awarded {
		t.Fatalf("first award: %v %v", awarded, err)
	}
	awarded, err = repo.Award(ctx, anna.ID, Reward{Kind: "skin", Name: "wood", Source: "event:test"}, time.Now())
	if err != nil || awarded {
		t.Fatalf("second award must not count: %v %v", awarded, err)
	}
	names, err := repo.Rewards(ctx, anna.ID, "skin")
	if err != nil || !slices.Equal(names, []string{"wood"}) {
		t.Fatalf("rewards: %v %v", names, err)
	}
}
