package solver_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/assets/levels"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
	"github.com/SoWieMarkus/schmubble/pkg/tiles"
)

var update = flag.Bool("update", false, "rewrite testdata/levels.golden.json")

const goldenFile = "testdata/levels.golden.json"

// TestSolverGolden solves every published level with zero, one and two
// jokers on the rack and compares all moves and scores with
// testdata/levels.golden.json. The solver must keep finding exactly the same
// moves when it is optimized; rewrite the file with -update only when its
// results are meant to change.
func TestSolverGolden(t *testing.T) {
	if testing.Short() || raceEnabled {
		// It runs on one goroutine, the race detector would only slow it down.
		t.Skip("solves every level three times")
	}
	got := map[string]string{}
	for _, code := range []language.Code{language.DE, language.EN} {
		lang, err := languages.GetLanguage(code)
		if err != nil {
			t.Fatal(err)
		}
		for _, l := range levels.List(string(code)) {
			for jokers := range 3 {
				b, rack, err := l.Position()
				if err != nil {
					t.Fatal(err)
				}
				for i := range jokers {
					rack[i] = tiles.Joker()
				}
				got[fmt.Sprintf("%s-%d-%d", code, l.Number, jokers)] = digest(solver.NewSolver(b, lang).Solve(rack))
			}
		}
	}

	if *update {
		raw, err := json.MarshalIndent(got, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(goldenFile, append(raw, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(goldenFile)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s: got %s, want %s", k, got[k], v)
		}
	}
	if len(got) != len(want) {
		t.Errorf("solved %d positions, the golden file has %d; new levels need -update", len(got), len(want))
	}
}

// digest is the number of moves and a hash of every move with its score.
func digest(results []solver.SolverResult) string {
	lines := make([]string, len(results))
	for i, r := range results {
		lines[i] = fmt.Sprintf("%s=%d", r.String(), r.Score)
	}
	slices.Sort(lines)
	h := sha256.New()
	for _, line := range lines {
		h.Write([]byte(line + "\n"))
	}
	return fmt.Sprintf("%d:%s", len(lines), hex.EncodeToString(h.Sum(nil))[:16])
}
