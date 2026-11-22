package languages

import (
	"encoding/json"
	"testing"
	"testing/fstest"
	"time"

	"github.com/SoWieMarkus/schmubble/pkg/content"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

// FakeDictionary is a replaced dictionary for UseFakeArchive.
type FakeDictionary struct {
	Language     language.Code
	Words        []string
	SupersededAt time.Time
}

// UseFakeArchive replaces the archive of replaced dictionaries with dicts
// for the rest of the test and returns their ids in the same order. It is
// meant for tests of other packages: the embedded archive may be empty.
// Tests that call it must not run in parallel with each other.
func UseFakeArchive(t testing.TB, dicts ...FakeDictionary) []string {
	t.Helper()
	fsys := fstest.MapFS{}
	index := []ArchivedDictionary{}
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
		entry := ArchivedDictionary{Language: d.Language, ID: content.ID(raw), SupersededAt: d.SupersededAt}
		fsys[entry.File()] = &fstest.MapFile{Data: raw}
		index = append(index, entry)
		ids[i] = entry.ID
	}
	raw, err := json.Marshal(index)
	if err != nil {
		t.Fatal(err)
	}
	fsys[ArchiveIndex] = &fstest.MapFile{Data: raw}
	previous := activeArchive.Swap(newArchive(fsys))
	t.Cleanup(func() { activeArchive.Store(previous) })
	return ids
}
