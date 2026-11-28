package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"hash/fnv"
	"log/slog"
	"math/rand/v2"
	"os"
	"path/filepath"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/board"
	"github.com/SoWieMarkus/schmubble/pkg/daily"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/level"
)

// maxDailyAttempts is how many rejected positions runDaily accepts per
// challenge before it gives up.
const maxDailyAttempts = 200

// runDaily writes the daily challenges of every language in codes for days
// days starting at first into dir, as <dir>/<language>/<date>.json. The
// position of a day only depends on language and date, so running it again
// gives the same challenges. Existing files are kept unless force is set:
// players may already have played them.
func runDaily(dir string, codes []string, first time.Time, days int, force, dryRun bool, opts level.Options) error {
	levelPath, err := levelFile("de")
	if err != nil {
		return err
	}
	for _, code := range codes {
		lang, err := languages.GetLanguage(language.Code(code))
		if err != nil {
			return fmt.Errorf("language %q: %w", code, err)
		}
		langOpts := opts
		if langOpts.Blocklist, err = loadBlocklist(levelPath, code); err != nil {
			return err
		}
		written, kept := 0, 0
		for i := range days {
			day := first.AddDate(0, 0, i)
			path := daily.Path(dir, code, day)
			if _, err := os.Stat(path); err == nil && !force {
				kept++
				continue
			}
			c, err := generateDaily(lang, code, day, langOpts)
			if err != nil {
				return fmt.Errorf("%s %s: %w", code, daily.FormatDate(day), err)
			}
			slog.Info("challenge", "language", code, "date", c.Date, "preset", c.Preset, "moves", c.Moves,
				"best", c.Solution.Score, "words", c.Solution.Words, "rack", c.Rack)
			written++
			if dryRun {
				continue
			}
			if err := saveDaily(path, c); err != nil {
				return err
			}
		}
		slog.Info("done", "language", code, "written", written, "kept", kept)
	}
	return nil
}

// generateDaily builds the challenge of a language on a day. Its seeds come
// from language and date, so the same day always gets the same position.
func generateDaily(lang *language.Language, code string, day time.Time, opts level.Options) (daily.Challenge, error) {
	date := daily.FormatDate(day)
	h := fnv.New64a()
	_, _ = h.Write([]byte(code + "/" + date))
	rng := rand.New(rand.NewPCG(h.Sum64(), 0))
	for range maxDailyAttempts {
		lvl, err := level.Generate(lang, opts, rng.Int64())
		if errors.Is(err, level.ErrRejected) {
			continue
		}
		if err != nil {
			return daily.Challenge{}, err
		}
		best, err := level.BestMove(lang, *lvl)
		if err != nil {
			return daily.Challenge{}, err
		}
		b, _, err := lvl.Position()
		if err != nil {
			return daily.Challenge{}, err
		}
		words := []string{best.Word}
		for _, w := range level.Words(b, best.Placements) {
			if w != best.Word {
				words = append(words, w)
			}
		}
		return daily.Challenge{
			Date:         date,
			Language:     code,
			Preset:       lvl.Preset,
			Board:        lvl.Board,
			Tiles:        lvl.Tiles,
			Rack:         lvl.Rack,
			Moves:        lvl.Moves,
			Seed:         lvl.Seed,
			PositionID:   lvl.PositionID,
			DictionaryID: lvl.DictionaryID,
			Solution: daily.Solution{
				Score:      best.Score,
				Placements: board.EncodeTilePlacements(best.Placements),
				Words:      words,
			},
		}, nil
	}
	return daily.Challenge{}, fmt.Errorf("gave up after %d rejected positions, relax the options", maxDailyAttempts)
}

func saveDaily(path string, c daily.Challenge) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o644)
}

// isFlagSet reports whether a flag was given on the command line.
func isFlagSet(name string) bool {
	set := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			set = true
		}
	})
	return set
}
