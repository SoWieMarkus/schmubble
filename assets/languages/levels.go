package languages

// The published single player levels, <code>/levels.json for every language
// that has them. The files are written by tools/level_generator, which
// appends new levels and never renumbers published ones: scores are stored by
// level number and position, a level that got a new position (-replace)
// starts over for every player.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"

	"github.com/SoWieMarkus/schmubble/pkg/level"
)

// LevelFile is the content of one level file.
type LevelFile struct {
	Language string        `json:"language"`
	Levels   []level.Level `json:"levels"`
}

var ErrLevelNotFound = errors.New("level not found")

var levelsByLanguage = map[string][]level.Level{}

var rawLevelsByLanguage = map[string][]byte{}

func init() {
	names, err := fs.Glob(files, "*/levels.json")
	if err != nil {
		panic(err)
	}
	for _, name := range names {
		raw, err := files.ReadFile(name)
		if err != nil {
			panic(err)
		}
		f, err := ParseLevels(raw)
		if err != nil {
			panic(fmt.Sprintf("levels %s: %v", name, err))
		}
		if want := path.Dir(name); f.Language != want {
			panic(fmt.Sprintf("levels %s: language %q does not match the folder", name, f.Language))
		}
		levelsByLanguage[f.Language] = f.Levels
		rawLevelsByLanguage[f.Language] = raw
	}
}

// ParseLevels decodes a level file and checks that the levels are numbered
// 1..n.
func ParseLevels(raw []byte) (LevelFile, error) {
	var f LevelFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return LevelFile{}, err
	}
	for i, l := range f.Levels {
		if l.Number != i+1 {
			return LevelFile{}, fmt.Errorf("level at index %d has number %d, expected %d", i, l.Number, i+1)
		}
	}
	return f, nil
}

// LevelsJSON returns the level file of a language as embedded, for clients
// that keep the levels offline. ok is false for languages without levels.
func LevelsJSON(code string) (raw []byte, ok bool) {
	raw, ok = rawLevelsByLanguage[code]
	return raw, ok
}

// LevelLanguages returns the codes of the languages with levels, sorted.
func LevelLanguages() []string {
	codes := make([]string, 0, len(levelsByLanguage))
	for code := range levelsByLanguage {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	return codes
}

// Levels returns the levels of a language in order. It is empty for
// languages without levels.
func Levels(code string) []level.Level {
	return levelsByLanguage[code]
}

// Level returns a level by language and number.
func Level(code string, number int) (level.Level, error) {
	list := levelsByLanguage[code]
	if number < 1 || number > len(list) {
		return level.Level{}, ErrLevelNotFound
	}
	return list[number-1], nil
}
