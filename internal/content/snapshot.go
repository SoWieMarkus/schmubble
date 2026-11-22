package content

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/SoWieMarkus/schmubble/assets/bots"
	"github.com/SoWieMarkus/schmubble/assets/languages"
	"github.com/SoWieMarkus/schmubble/assets/levels"
	"github.com/SoWieMarkus/schmubble/pkg/language"
)

// SnapshotManifest is the name of the manifest in a snapshot.
const SnapshotManifest = "manifest.json"

// WriteSnapshot writes the current content to dir, laid out like the routes
// of /content: manifest.json and every file at the URL of the manifest
// without the leading /content/. The apps ship a snapshot, so they work
// offline from the first start and only download what changed later.
func WriteSnapshot(dir string) error {
	m, err := buildManifest()
	if err != nil {
		return err
	}
	write := func(url string, data []byte) error {
		path := filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(url, "/content/")))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		return os.WriteFile(path, data, 0o644)
	}
	if err := write(m.Bots.URL, bots.RosterJSON()); err != nil {
		return err
	}
	for _, l := range m.Languages {
		code := language.Code(l.Code)
		dict, err := languages.Dictionary(code)
		if err != nil {
			return err
		}
		meta, err := languages.Meta(code)
		if err != nil {
			return err
		}
		if err := write(l.Dictionary.URL, dict); err != nil {
			return err
		}
		if err := write(l.Meta.URL, meta); err != nil {
			return err
		}
		if l.Levels != nil {
			raw, ok := levels.Raw(l.Code)
			if !ok {
				return fmt.Errorf("levels of %s disappeared", l.Code)
			}
			if err := write(l.Levels.URL, raw); err != nil {
				return err
			}
		}
	}
	raw, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, SnapshotManifest), append(raw, '\n'), 0o644)
}
