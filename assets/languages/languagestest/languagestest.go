// Package languagestest helps tests that need replaced dictionaries.
package languagestest

import (
	"encoding/json"
	"testing"
	"testing/fstest"
	"time"

	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/pkg/content"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

// Dictionary is a replaced dictionary for Archive.
type Dictionary struct {
	Language     language.Code
	Words        []string
	SupersededAt time.Time
}

// Archive replaces the archive of package languages with dicts for the rest
// of the test and returns their ids in the same order. Tests that call it
// must not run in parallel with each other.
func Archive(t *testing.T, dicts ...Dictionary) []string {
	t.Helper()
	fsys := fstest.MapFS{}
	index := []languages.ArchivedDictionary{}
	ids := make([]string, len(dicts))
	for i, d := range dicts {
		dawg, err := language.NewDAWG(d.Words...)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := dawg.MarshalBinary()
		if err != nil {
			t.Fatal(err)
		}
		entry := languages.ArchivedDictionary{Language: d.Language, ID: content.ID(raw), SupersededAt: d.SupersededAt}
		fsys[entry.File()] = &fstest.MapFile{Data: raw}
		index = append(index, entry)
		ids[i] = entry.ID
	}
	raw, err := json.Marshal(index)
	if err != nil {
		t.Fatal(err)
	}
	fsys[languages.ArchiveIndex] = &fstest.MapFile{Data: raw}
	t.Cleanup(languages.UseArchive(fsys))
	return ids
}
