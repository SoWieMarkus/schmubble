// Package levels holds the published single player levels, one JSON file per
// language. The files are written by tools/level_generator, which appends
// new levels and never renumbers published ones: scores are stored by level
// number.
package levels

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/SoWieMarkus/schmubble/pkg/level"
)

// File is the content of one level file.
type File struct {
	Language string        `json:"language"`
	Levels   []level.Level `json:"levels"`
}

var ErrLevelNotFound = errors.New("level not found")

//go:embed *.json
var files embed.FS

var byLanguage = map[string][]level.Level{}

func init() {
	entries, err := fs.Glob(files, "*.json")
	if err != nil {
		panic(err)
	}
	for _, name := range entries {
		raw, err := files.ReadFile(name)
		if err != nil {
			panic(err)
		}
		f, err := Parse(raw)
		if err != nil {
			panic(fmt.Sprintf("levels %s: %v", name, err))
		}
		if want := strings.TrimSuffix(path.Base(name), ".json"); f.Language != want {
			panic(fmt.Sprintf("levels %s: language %q does not match the file name", name, f.Language))
		}
		byLanguage[f.Language] = f.Levels
	}
}

// Parse decodes a level file and checks that the levels are numbered 1..n.
func Parse(raw []byte) (File, error) {
	var f File
	if err := json.Unmarshal(raw, &f); err != nil {
		return File{}, err
	}
	for i, l := range f.Levels {
		if l.Number != i+1 {
			return File{}, fmt.Errorf("level at index %d has number %d, expected %d", i, l.Number, i+1)
		}
	}
	return f, nil
}

// List returns the levels of a language in order. It is empty for languages
// without levels.
func List(code string) []level.Level {
	return byLanguage[code]
}

// Get returns a level by language and number.
func Get(code string, number int) (level.Level, error) {
	list := byLanguage[code]
	if number < 1 || number > len(list) {
		return level.Level{}, ErrLevelNotFound
	}
	return list[number-1], nil
}
