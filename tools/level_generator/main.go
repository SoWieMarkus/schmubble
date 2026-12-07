// Command level_generator creates single player levels and appends them to
// assets/languages/<language>/levels.json. Published levels are never renumbered and
// their positions never change, because the server stores the scores of
// players by number. With -rerate it solves the published levels again after
// the dictionary changed and updates their thresholds. With -daily it writes
// daily challenges into a directory instead, see runDaily.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/daily"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/SoWieMarkus/schmubble/pkg/level"
)

func main() {
	defaults := level.DefaultOptions()
	code := flag.String("language", "de", "language of the levels (de, en)")
	count := flag.Int("count", 10, "number of levels to add")
	seed := flag.Int64("seed", 0, "seed for reproducible runs, 0 picks one at random")
	presets := flag.String("presets", "", "comma separated board presets to pick from, empty for all")
	maxAttempts := flag.Int("max-attempts", 0, "give up after this many rejected positions, 0 means 50 per level")
	dryRun := flag.Bool("dry-run", false, "print the levels without saving them")
	replace := flag.String("replace", "", "comma separated numbers of published levels to give a new position instead of adding levels, scores of players on them become meaningless")
	rerate := flag.Bool("rerate", false, "solve the published levels again with the current dictionary and update their thresholds instead of adding levels")
	dailyDir := flag.String("daily", "", "write daily challenges into this directory instead of adding levels, one file per language and day")
	from := flag.String("from", "", "first day of the daily challenges (YYYY-MM-DD), empty for tomorrow")
	days := flag.Int("days", 30, "number of days of daily challenges to write")
	force := flag.Bool("force", false, "overwrite daily challenges that exist already")
	salt := flag.String("salt", os.Getenv("SCHMUBBLE_DAILY_SALT"), "secret mixed into the seeds of the daily challenges, defaults to $SCHMUBBLE_DAILY_SALT; without it anyone with the code could compute future challenges")
	flag.IntVar(&defaults.MinTurns, "min-turns", defaults.MinTurns, "fewest moves of the simulated opening")
	flag.IntVar(&defaults.MaxTurns, "max-turns", defaults.MaxTurns, "most moves of the simulated opening")
	flag.IntVar(&defaults.MinMoves, "min-moves", defaults.MinMoves, "fewest legal moves a level needs")
	flag.IntVar(&defaults.MinDistinctScores, "min-scores", defaults.MinDistinctScores, "fewest different move scores a level needs")
	flag.IntVar(&defaults.MinBestScore, "min-best", defaults.MinBestScore, "lowest score the best move may have")
	flag.IntVar(&defaults.MaxJokers, "max-jokers", defaults.MaxJokers, "most jokers on the rack")
	flag.Float64Var(&defaults.BronzePercentile, "bronze", defaults.BronzePercentile, "share of moves below bronze")
	flag.Float64Var(&defaults.SilverPercentile, "silver", defaults.SilverPercentile, "share of moves below silver")
	flag.Float64Var(&defaults.GoldPercentile, "gold", defaults.GoldPercentile, "share of moves below gold")
	flag.Parse()

	if *presets != "" {
		defaults.Presets = strings.Split(*presets, ",")
	}
	if *maxAttempts == 0 {
		*maxAttempts = *count * 50
	}
	if *seed == 0 {
		*seed = time.Now().UnixNano()
	}

	if *dailyDir != "" {
		if *salt == "" {
			slog.Error("daily challenges need a secret -salt (or SCHMUBBLE_DAILY_SALT), keep it the same for every run")
			os.Exit(1)
		}
		first := daily.Today(time.Now()).AddDate(0, 0, 1)
		if *from != "" {
			parsed, err := daily.ParseDate(*from)
			if err != nil {
				slog.Error("invalid -from", "value", *from)
				os.Exit(1)
			}
			first = parsed
		}
		codes := strings.Split(*code, ",")
		if !isFlagSet("language") {
			codes = []string{"de", "en"}
		}
		if err := runDaily(*dailyDir, codes, first, *days, *salt, *force, *dryRun, defaults); err != nil {
			slog.Error("daily generation failed", "error", err)
			os.Exit(1)
		}
		return
	}
	if *rerate {
		if err := runRerate(*code, *dryRun, defaults); err != nil {
			slog.Error("rerating failed", "error", err)
			os.Exit(1)
		}
		return
	}
	var numbers []int
	if *replace != "" {
		for _, s := range strings.Split(*replace, ",") {
			n, err := strconv.Atoi(strings.TrimSpace(s))
			if err != nil {
				slog.Error("invalid level number", "value", s)
				os.Exit(1)
			}
			numbers = append(numbers, n)
		}
		*count = len(numbers)
		*maxAttempts = *count * 50
	}
	if err := run(*code, *count, numbers, *seed, *maxAttempts, *dryRun, defaults); err != nil {
		slog.Error("level generation failed", "error", err)
		os.Exit(1)
	}
}

// run adds count new levels, or with replace gives the published levels of
// those numbers new positions.
func run(code string, count int, replace []int, seed int64, maxAttempts int, dryRun bool, opts level.Options) error {
	lang, err := languages.GetLanguage(language.Code(code))
	if err != nil {
		return fmt.Errorf("language %q: %w", code, err)
	}
	path, err := levelFile(code)
	if err != nil {
		return err
	}
	file, err := load(path, code)
	if err != nil {
		return err
	}
	if opts.Blocklist, err = loadBlocklist(path, code); err != nil {
		return err
	}
	known := map[int64]bool{}
	for _, l := range file.Levels {
		known[l.Seed] = true
	}
	for _, n := range replace {
		if n < 1 || n > len(file.Levels) {
			return fmt.Errorf("level %d does not exist", n)
		}
	}

	slog.Info("generating levels", "language", code, "count", count, "seed", seed, "existing", len(file.Levels))
	rng := rand.New(rand.NewPCG(uint64(seed), 0))
	added, rejected := 0, 0
	started := time.Now()
	for added < count {
		if rejected >= maxAttempts {
			return fmt.Errorf("gave up after %d rejected positions, relax the options", rejected)
		}
		attempt := rng.Int64()
		if known[attempt] {
			continue
		}
		lvl, err := level.Generate(lang, opts, attempt)
		if errors.Is(err, level.ErrRejected) {
			rejected++
			slog.Debug("rejected", "seed", attempt, "reason", err)
			continue
		}
		if err != nil {
			return err
		}
		known[attempt] = true
		if replace != nil {
			lvl.Number = replace[added]
			file.Levels[lvl.Number-1] = *lvl
		} else {
			lvl.Number = len(file.Levels) + 1
			file.Levels = append(file.Levels, *lvl)
		}
		added++
		slog.Info("level", "number", lvl.Number, "preset", lvl.Preset, "moves", lvl.Moves,
			"bronze", lvl.Thresholds.Bronze, "silver", lvl.Thresholds.Silver,
			"gold", lvl.Thresholds.Gold, "champion", lvl.Thresholds.Champion, "rack", lvl.Rack)
	}
	slog.Info("done", "added", added, "rejected", rejected, "took", time.Since(started).Round(time.Millisecond))

	if dryRun {
		return nil
	}
	return save(path, file)
}

// runRerate solves every published level again with the current dictionary
// and updates moves, thresholds and ids. Positions are never changed. Levels
// that are no good anymore are marked legacy instead of being replaced, so
// their numbers and the scores of players stay valid.
func runRerate(code string, dryRun bool, opts level.Options) error {
	lang, err := languages.GetLanguage(language.Code(code))
	if err != nil {
		return fmt.Errorf("language %q: %w", code, err)
	}
	path, err := levelFile(code)
	if err != nil {
		return err
	}
	file, err := load(path, code)
	if err != nil {
		return err
	}

	slog.Info("rerating levels", "language", code, "dictionary", lang.DictionaryID, "levels", len(file.Levels))
	changed, legacy := 0, 0
	for i, l := range file.Levels {
		if l.DictionaryID == lang.DictionaryID && l.PositionID == l.ComputePositionID() {
			continue
		}
		rerated, err := level.Rerate(lang, l, opts)
		if err != nil {
			return fmt.Errorf("level %d: %w", l.Number, err)
		}
		if rerated.Legacy {
			legacy++
		}
		if rerated.Thresholds != l.Thresholds || rerated.Moves != l.Moves || rerated.Legacy != l.Legacy {
			slog.Info("level changed", "number", l.Number, "moves", fmt.Sprintf("%d -> %d", l.Moves, rerated.Moves),
				"thresholds", fmt.Sprintf("%+v -> %+v", l.Thresholds, rerated.Thresholds), "legacy", rerated.Legacy)
		}
		file.Levels[i] = rerated
		changed++
	}
	slog.Info("done", "updated", changed, "legacy", legacy)

	if dryRun || changed == 0 {
		return nil
	}
	return save(path, file)
}

// levelFile is assets/languages/<code>/levels.json, relative to this source file so
// the tool works from any directory.
func levelFile(code string) (string, error) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		return "", errors.New("cannot locate the tool directory")
	}
	return filepath.Join(filepath.Dir(current), "..", "..", "assets", "languages", code, "levels.json"), nil
}

// loadBlocklist reads assets/languages/<code>/blocklist.txt next to the level
// file. Every language needs one, so no level slips out unchecked.
func loadBlocklist(levelPath, code string) (level.Blocklist, error) {
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(levelPath), "blocklist.txt"))
	if err != nil {
		return nil, fmt.Errorf("blocklist: %w", err)
	}
	return level.ParseBlocklist(string(raw)), nil
}

func load(path, code string) (languages.LevelFile, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return languages.LevelFile{Language: code, Levels: []level.Level{}}, nil
	}
	if err != nil {
		return languages.LevelFile{}, err
	}
	return languages.ParseLevels(raw)
}

func save(path string, file languages.LevelFile) error {
	raw, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
		return err
	}
	slog.Info("saved", "file", path, "levels", len(file.Levels))
	return nil
}
