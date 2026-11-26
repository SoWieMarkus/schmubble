// Command level_audit prints the words of every published level, the ones on
// the board and the ones of the best moves, so a person can read them over.
// Words the blocklist of the language catches are marked with !.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/assets/levels"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/level"
	"github.com/SoWieMarkus/schmubble/pkg/solver"
)

func main() {
	code := flag.String("language", "de", "language of the levels (de, en)")
	from := flag.Int("from", 1, "first level to print")
	flag.Parse()
	if err := run(*code, *from); err != nil {
		slog.Error("audit failed", "error", err)
		os.Exit(1)
	}
}

func run(code string, from int) error {
	lang, err := languages.GetLanguage(language.Code(code))
	if err != nil {
		return fmt.Errorf("language %q: %w", code, err)
	}
	blocklist, err := loadBlocklist(code)
	if err != nil {
		return err
	}
	flagged := 0
	for _, l := range levels.List(code) {
		if l.Number < from {
			continue
		}
		b, rack, err := l.Position()
		if err != nil {
			return err
		}
		best := []string{}
		for _, m := range solver.NewSolver(b, lang).Solve(rack) {
			if m.Score == l.Thresholds.Champion {
				best = append(best, mark(level.Words(b, m.Placements), blocklist, "+"))
			}
		}
		slices.Sort(best)
		line := fmt.Sprintf("%s %3d | board: %s | best (%d): %s", code, l.Number,
			mark(level.Words(b, nil), blocklist, " "), l.Thresholds.Champion, strings.Join(slices.Compact(best), " / "))
		if strings.Contains(line, "!") {
			flagged++
		}
		fmt.Println(line)
	}
	fmt.Printf("%d levels with blocked words\n", flagged)
	return nil
}

func mark(words []string, blocklist level.Blocklist, sep string) string {
	marked := make([]string, len(words))
	for i, w := range words {
		marked[i] = w
		if _, blocked := blocklist.Blocked(w); blocked {
			marked[i] = "!" + w
		}
	}
	return strings.Join(marked, sep)
}

func loadBlocklist(code string) (level.Blocklist, error) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		return nil, errors.New("cannot locate the tool directory")
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(current), "..", "..", "assets", "levels", "blocklist", code+".txt"))
	if err != nil {
		return nil, fmt.Errorf("blocklist: %w", err)
	}
	return level.ParseBlocklist(string(raw)), nil
}
