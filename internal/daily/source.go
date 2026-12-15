package daily

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	pkgdaily "github.com/SoWieMarkus/schmubble/pkg/daily"
)

// Source finds the challenge of a language on a day.
type Source interface {
	// Get returns the challenge or ErrNotFound.
	Get(code string, day time.Time) (*pkgdaily.Challenge, error)
	// Has reports whether any language has a challenge on day.
	Has(day time.Time) bool
	// First returns the day of the earliest challenge in any language. It
	// reports false when there is none.
	First() (time.Time, bool)
}

// missingTTL is how long DirSource remembers that a file is missing. Files
// are added by running the generator on the server, so a missing file may
// show up later.
const missingTTL = 10 * time.Minute

// DirSource reads challenges from a directory as written by
// tools/level_generator -daily: <dir>/<language>/<date>.json. Files are read
// on first use and kept, a challenge never changes once its day started.
type DirSource struct {
	dir   string
	codes []string
	now   func() time.Time

	mu      sync.Mutex
	found   map[key]*pkgdaily.Challenge
	missing map[key]time.Time
}

type key struct {
	code string
	day  string
}

// NewDirSource creates a source for the languages of assets/languages.
func NewDirSource(dir string) *DirSource {
	codes := []string{}
	for _, c := range languages.GetAvailableLanguageCodes() {
		codes = append(codes, string(c))
	}
	return &DirSource{
		dir:     dir,
		codes:   codes,
		now:     time.Now,
		found:   map[key]*pkgdaily.Challenge{},
		missing: map[key]time.Time{},
	}
}

func (s *DirSource) Get(code string, day time.Time) (*pkgdaily.Challenge, error) {
	k := key{code: code, day: pkgdaily.FormatDate(day)}
	s.mu.Lock()
	if c, ok := s.found[k]; ok {
		s.mu.Unlock()
		return c, nil
	}
	if at, ok := s.missing[k]; ok && s.now().Sub(at) < missingTTL {
		s.mu.Unlock()
		return nil, ErrNotFound
	}
	s.mu.Unlock()

	c, err := s.read(code, day)
	s.mu.Lock()
	defer s.mu.Unlock()
	if errors.Is(err, ErrNotFound) {
		s.missing[k] = s.now()
		return nil, err
	}
	if err != nil {
		return nil, err
	}
	delete(s.missing, k)
	s.found[k] = c
	return c, nil
}

func (s *DirSource) read(code string, day time.Time) (*pkgdaily.Challenge, error) {
	raw, err := os.ReadFile(pkgdaily.Path(s.dir, code, day))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read challenge: %w", err)
	}
	c, err := pkgdaily.Parse(raw)
	if err != nil {
		// A broken file is an operator error. Players see no challenge
		// rather than an error on every request.
		slog.Error("invalid daily challenge", "language", code, "date", pkgdaily.FormatDate(day), "error", err)
		return nil, ErrNotFound
	}
	if c.Language != code || c.Date != pkgdaily.FormatDate(day) {
		slog.Error("daily challenge in the wrong file", "language", code, "date", pkgdaily.FormatDate(day),
			"file language", c.Language, "file date", c.Date)
		return nil, ErrNotFound
	}
	return &c, nil
}

func (s *DirSource) Has(day time.Time) bool {
	for _, code := range s.codes {
		if _, err := s.Get(code, day); err == nil {
			return true
		}
	}
	return false
}

// First goes by the file names, the files are not read.
func (s *DirSource) First() (time.Time, bool) {
	var first time.Time
	for _, code := range s.codes {
		entries, err := os.ReadDir(filepath.Join(s.dir, code))
		if err != nil {
			continue
		}
		for _, e := range entries {
			name, ok := strings.CutSuffix(e.Name(), ".json")
			if !ok {
				continue
			}
			day, err := pkgdaily.ParseDate(name)
			if err != nil {
				continue
			}
			if first.IsZero() || day.Before(first) {
				first = day
			}
		}
	}
	return first, !first.IsZero()
}

// upcomingWarning is how many days of challenges should be ready.
const upcomingWarning = 7

// Check logs a warning for every language that has fewer than a week of
// challenges ahead, or whose challenge of today was computed with another
// dictionary than the current one. It runs at startup.
func (s *DirSource) Check() {
	today := pkgdaily.Today(s.now())
	for _, code := range s.codes {
		ready := 0
		for i := range upcomingWarning {
			if _, err := s.Get(code, today.AddDate(0, 0, i)); err == nil {
				ready++
			}
		}
		if ready < upcomingWarning {
			slog.Warn("few daily challenges ahead, run tools/level_generator -daily", "language", code, "dir", s.dir, "days", ready)
		}
		c, err := s.Get(code, today)
		if err != nil {
			continue
		}
		if lang, err := lookupLanguage(code); err == nil && lang.DictionaryID != c.DictionaryID {
			slog.Warn("daily challenge was computed with another dictionary, its solution may be off",
				"language", code, "date", c.Date, "challenge", c.DictionaryID, "current", lang.DictionaryID)
		}
	}
}
