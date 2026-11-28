package level

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

// RackSize is the number of tiles the player gets.
const RackSize = 7

// Options control how levels are generated.
type Options struct {
	// Board presets to pick from. Empty means every preset.
	Presets []string
	// Number of moves played by the simulated opening, picked at random
	// between MinTurns and MaxTurns (both inclusive).
	MinTurns int
	MaxTurns int
	// The opening plays one of the best moves, picked at random among the
	// top OpeningTop share of all moves (0 < OpeningTop <= 1). Smaller values
	// give denser, more interesting boards.
	OpeningTop float64
	// A level needs at least this many legal moves.
	MinMoves int
	// A level needs at least this many different scores, otherwise the
	// medals cannot be told apart.
	MinDistinctScores int
	// The best move must score at least this much.
	MinBestScore int
	// Most jokers on the player's rack. Every joker makes solving slower.
	MaxJokers int
	// Share of all moves that score less than a medal: 0.5 for bronze means
	// half of all legal moves earn no medal.
	BronzePercentile float64
	SilverPercentile float64
	GoldPercentile   float64
	// Words on the board and words of the best moves must not contain any
	// of these. Empty allows every word of the dictionary.
	Blocklist Blocklist
}

// DefaultOptions are tuned to give levels with plenty of moves and medals
// that need increasingly good moves.
func DefaultOptions() Options {
	return Options{
		MinTurns:          2,
		MaxTurns:          6,
		OpeningTop:        0.3,
		MinMoves:          40,
		MinDistinctScores: 10,
		MinBestScore:      20,
		MaxJokers:         1,
		BronzePercentile:  0.5,
		SilverPercentile:  0.8,
		GoldPercentile:    0.95,
	}
}

// ErrRejected is returned when a generated position does not make a good
// level. Generating again with another seed usually succeeds.
var ErrRejected = errors.New("position rejected")

// Generate builds a level from seed: it picks a board preset, plays a short
// opening with the solver, deals a rack and solves the position. The level is
// rejected (ErrRejected) when it has too few moves or the medal thresholds do
// not differ. The same seed always gives the same level.
func Generate(lang *language.Language, opts Options, seed int64) (*Level, error) {
	rng := rand.New(rand.NewPCG(uint64(seed), uint64(seed)^0x5eed))

	presets := opts.Presets
	if len(presets) == 0 {
		presets = board.Presets()
	}
	preset := presets[rng.IntN(len(presets))]
	b, err := board.Preset(preset)
	if err != nil {
		return nil, err
	}

	bag := sortedBag(lang)
	bag.Shuffle(rng.Int64())

	turns := opts.MinTurns
	if opts.MaxTurns > opts.MinTurns {
		turns += rng.IntN(opts.MaxTurns - opts.MinTurns + 1)
	}
	placed := []board.TilePlacement{}
	rack := tiles.Rack{}
	for range turns {
		rack.Add(bag.Draw(RackSize - len(rack))...)
		moves := solver.NewSolver(b, lang).Solve(rack)
		if len(moves) == 0 {
			return nil, fmt.Errorf("%w: no move in the opening", ErrRejected)
		}
		solver.SortBestFirst(moves)
		top := max(1, int(float64(len(moves))*opts.OpeningTop))
		move := moves[rng.IntN(top)]
		if err := b.SetTile(move.Placements...); err != nil {
			return nil, fmt.Errorf("opening move: %w", err)
		}
		for _, p := range move.Placements {
			if _, err := rack.Pop(rackTile(p.Tile)); err != nil {
				return nil, fmt.Errorf("opening move: %w", err)
			}
		}
		placed = append(placed, move.Placements...)
	}

	// The player gets a fresh rack. The leftover tiles of the opening go back
	// into the bag, so the rack is not biased towards tiles nobody could use.
	bag = append(bag, rack...)
	bag.Shuffle(rng.Int64())
	playerRack := tiles.Rack(bag.Draw(RackSize))
	if len(playerRack) < RackSize {
		return nil, fmt.Errorf("%w: bag is empty", ErrRejected)
	}
	if jokers(playerRack) > opts.MaxJokers {
		return nil, fmt.Errorf("%w: too many jokers", ErrRejected)
	}

	moves := solver.NewSolver(b, lang).Solve(playerRack)
	scores := make([]int, len(moves))
	for i, m := range moves {
		scores[i] = m.Score
	}
	thresholds, err := Rate(scores, opts)
	if err != nil {
		return nil, err
	}
	if err := checkWords(b, moves, thresholds.Champion, opts.Blocklist); err != nil {
		return nil, err
	}

	l := &Level{
		Preset:       preset,
		Board:        b.Encode(),
		Tiles:        board.EncodeTilePlacements(placed),
		Rack:         playerRack.Encode(),
		Thresholds:   thresholds,
		Moves:        len(moves),
		Seed:         seed,
		DictionaryID: lang.DictionaryID,
	}
	l.PositionID = l.ComputePositionID()
	return l, nil
}

// Rerate solves the position of l again with lang and derives its thresholds
// anew, for example after the dictionary changed. The position itself is
// never touched. When the position no longer makes a good level, the result
// is marked Legacy: it keeps its old thresholds, capped to the new best
// move, so the level and the scores of players stay valid.
func Rerate(lang *language.Language, l Level, opts Options) (Level, error) {
	b, rack, err := l.Position()
	if err != nil {
		return Level{}, err
	}
	moves := solver.NewSolver(b, lang).Solve(rack)
	scores := make([]int, len(moves))
	best := 0
	for i, m := range moves {
		scores[i] = m.Score
		best = max(best, m.Score)
	}

	l.Moves = len(moves)
	l.DictionaryID = lang.DictionaryID
	l.PositionID = l.ComputePositionID()
	thresholds, err := Rate(scores, opts)
	switch {
	case err == nil:
		l.Thresholds = thresholds
		l.Legacy = false
	case errors.Is(err, ErrRejected):
		l.Thresholds = Thresholds{
			Bronze:   min(l.Thresholds.Bronze, best),
			Silver:   min(l.Thresholds.Silver, best),
			Gold:     min(l.Thresholds.Gold, best),
			Champion: best,
		}
		l.Legacy = true
	default:
		return Level{}, err
	}
	return l, nil
}

// Rate derives the medal thresholds from the scores of all legal moves. It
// fails with ErrRejected when the moves cannot carry four distinct medals.
func Rate(scores []int, opts Options) (Thresholds, error) {
	if len(scores) < opts.MinMoves {
		return Thresholds{}, fmt.Errorf("%w: only %d moves", ErrRejected, len(scores))
	}
	sorted := slices.Clone(scores)
	slices.Sort(sorted)
	if distinct := len(slices.Compact(slices.Clone(sorted))); distinct < opts.MinDistinctScores {
		return Thresholds{}, fmt.Errorf("%w: only %d different scores", ErrRejected, distinct)
	}
	t := Thresholds{
		Bronze:   percentile(sorted, opts.BronzePercentile),
		Silver:   percentile(sorted, opts.SilverPercentile),
		Gold:     percentile(sorted, opts.GoldPercentile),
		Champion: sorted[len(sorted)-1],
	}
	if t.Champion < opts.MinBestScore {
		return Thresholds{}, fmt.Errorf("%w: best move scores only %d", ErrRejected, t.Champion)
	}
	if !t.Valid() {
		return Thresholds{}, fmt.Errorf("%w: thresholds %+v do not differ", ErrRejected, t)
	}
	return t, nil
}

// checkWords rejects the position when a word on the board or a word of a
// best move is blocked: the board is shown to every player, and the best
// move is shown as the solution.
func checkWords(b *board.Board, moves []solver.SolverResult, champion int, blocklist Blocklist) error {
	if len(blocklist) == 0 {
		return nil
	}
	words := Words(b, nil)
	for _, m := range moves {
		if m.Score == champion {
			words = append(words, Words(b, m.Placements)...)
		}
	}
	for _, w := range words {
		if entry, blocked := blocklist.Blocked(w); blocked {
			return fmt.Errorf("%w: %s contains blocked %s", ErrRejected, w, entry)
		}
	}
	return nil
}

// percentile returns the score below which roughly share q of the sorted
// scores lie.
func percentile(sorted []int, q float64) int {
	idx := int(math.Round(q * float64(len(sorted)-1)))
	return sorted[min(max(idx, 0), len(sorted)-1)]
}

// sortedBag builds the full bag of the language in a fixed order. The
// language stores its distribution in a map, whose order changes between
// runs, and the same seed must give the same level.
func sortedBag(lang *language.Language) tiles.Bag {
	bag, _ := tiles.NewBagFromLanguage(lang)
	slices.SortFunc(*bag, func(a, b tiles.Tile) int {
		return cmp.Or(cmp.Compare(a.Letter, b.Letter), cmp.Compare(a.Score, b.Score))
	})
	return *bag
}

// rackTile is the tile on the rack a placed tile comes from: a joker is
// placed with a letter but lies on the rack as a plain joker.
func rackTile(t tiles.Tile) tiles.Tile {
	if t.IsJoker {
		return tiles.Joker()
	}
	return t
}

func jokers(r tiles.Rack) int {
	n := 0
	for _, t := range r {
		if t.IsJoker {
			n++
		}
	}
	return n
}

// BestMove solves the position of l and returns its best move. Of moves with
// equal score it picks the first by encoding, so the result does not depend
// on the order the solver finds moves in.
func BestMove(lang *language.Language, l Level) (solver.SolverResult, error) {
	b, rack, err := l.Position()
	if err != nil {
		return solver.SolverResult{}, err
	}
	moves := solver.NewSolver(b, lang).Solve(rack)
	if len(moves) == 0 {
		return solver.SolverResult{}, fmt.Errorf("%w: no legal move", ErrRejected)
	}
	solver.SortBestFirst(moves)
	return moves[0], nil
}
