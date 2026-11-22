package languages

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/SoWieMarkus/schmubble/pkg/content"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

// ErrDictionaryNotFound is returned for a dictionary id that is neither the
// current dictionary of a language nor in its archive.
var ErrDictionaryNotFound = errors.New("dictionary not found")

// ArchiveDir is where replaced dictionaries are kept, relative to this
// package: dictionaries/archive/<language>-<id>.dawg, listed in index.json.
const ArchiveDir = "dictionaries/archive"

// ArchiveIndex is the file in ArchiveDir that lists the archived dictionaries.
const ArchiveIndex = "index.json"

// ArchivedDictionary is a dictionary that was replaced by a newer one. Moves
// played with it stay valid, so the server keeps it to check them.
type ArchivedDictionary struct {
	Language language.Code `json:"language"`
	ID       string        `json:"id"`
	// Day the dictionary stopped being the current one.
	SupersededAt time.Time `json:"supersededAt"`
}

// File is the name of the encoded dictionary inside ArchiveDir.
func (a ArchivedDictionary) File() string {
	return string(a.Language) + "-" + a.ID + ".dawg"
}

// archiveCacheSize is the number of archived dictionaries kept decoded.
const archiveCacheSize = 4

// archive reads replaced dictionaries from a file system laid out like
// ArchiveDir and keeps the most recently used ones decoded.
type archive struct {
	fsys fs.FS

	once  sync.Once
	index []ArchivedDictionary
	err   error

	mu sync.Mutex
	// Most recently used first.
	cache []*language.Language
}

var activeArchive atomic.Pointer[archive]

func init() {
	activeArchive.Store(newArchive(mustSub(archiveFS, ArchiveDir)))
}

func currentArchive() *archive { return activeArchive.Load() }

// UseArchive replaces the archive with fsys, laid out like ArchiveDir, until
// restore is called. It is meant for tests of other packages that need
// replaced dictionaries; such tests must not run in parallel with each
// other.
func UseArchive(fsys fs.FS) (restore func()) {
	previous := activeArchive.Swap(newArchive(fsys))
	return func() { activeArchive.Store(previous) }
}

func newArchive(fsys fs.FS) *archive { return &archive{fsys: fsys} }

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}

func (a *archive) entries() ([]ArchivedDictionary, error) {
	a.once.Do(func() {
		raw, err := fs.ReadFile(a.fsys, ArchiveIndex)
		if err != nil {
			a.err = err
			return
		}
		a.err = json.Unmarshal(raw, &a.index)
	})
	return a.index, a.err
}

func (a *archive) find(code language.Code, id string) (ArchivedDictionary, error) {
	index, err := a.entries()
	if err != nil {
		return ArchivedDictionary{}, err
	}
	for _, e := range index {
		if e.Language == code && e.ID == id {
			return e, nil
		}
	}
	return ArchivedDictionary{}, ErrDictionaryNotFound
}

// language returns current with the archived dictionary id.
func (a *archive) language(current *language.Language, id string) (*language.Language, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for i, l := range a.cache {
		if l.Code == current.Code && l.DictionaryID == id {
			copy(a.cache[1:i+1], a.cache[:i])
			a.cache[0] = l
			return l, nil
		}
	}

	entry, err := a.find(current.Code, id)
	if err != nil {
		return nil, err
	}
	raw, err := fs.ReadFile(a.fsys, entry.File())
	if err != nil {
		return nil, fmt.Errorf("archived dictionary %s: %w", entry.File(), err)
	}
	if got := content.ID(raw); got != id {
		return nil, fmt.Errorf("archived dictionary %s has id %s", entry.File(), got)
	}
	dict, err := language.Load(raw)
	if err != nil {
		return nil, fmt.Errorf("archived dictionary %s: %w", entry.File(), err)
	}
	l := *current
	l.Dictionary = dict
	l.DictionaryID = id
	a.cache = append([]*language.Language{&l}, a.cache...)
	if len(a.cache) > archiveCacheSize {
		a.cache = a.cache[:archiveCacheSize]
	}
	return &l, nil
}

// Archive lists the replaced dictionaries of every language.
func Archive() ([]ArchivedDictionary, error) {
	index, err := currentArchive().entries()
	return slices.Clone(index), err
}

// GetLanguageWithDictionary returns the language with the dictionary of id:
// the current language when id is its dictionary, otherwise the letters of
// the current language with an archived dictionary. Archived dictionaries
// are decoded on first use and a few of them stay cached.
func GetLanguageWithDictionary(code language.Code, id string) (*language.Language, error) {
	current, err := GetLanguage(code)
	if err != nil {
		return nil, err
	}
	if id == current.DictionaryID {
		return current, nil
	}
	return currentArchive().language(current, id)
}

// DictionaryData returns the encoded dictionary of a language with id: the
// current one or one of the archive.
func DictionaryData(code language.Code, id string) ([]byte, error) {
	current, err := GetLanguage(code)
	if err != nil {
		return nil, err
	}
	if id == current.DictionaryID {
		return Dictionary(code)
	}
	entry, err := currentArchive().find(code, id)
	if err != nil {
		return nil, err
	}
	return fs.ReadFile(currentArchive().fsys, entry.File())
}

// Superseded returns when the dictionary id of a language was replaced. ok
// is false for the current dictionary and for unknown ids.
func Superseded(code language.Code, id string) (at time.Time, ok bool) {
	entry, err := currentArchive().find(code, id)
	if err != nil {
		return time.Time{}, false
	}
	return entry.SupersededAt, true
}
