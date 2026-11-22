package content

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pkgcontent "github.com/SoWieMarkus/schmubble/pkg/content"
)

func TestWriteSnapshot(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := WriteSnapshot(dir); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(dir, SnapshotManifest))
	if err != nil {
		t.Fatal(err)
	}
	var m ManifestResponse
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	files := []FileResponse{m.Bots}
	for _, l := range m.Languages {
		files = append(files, l.Dictionary, l.Meta)
		if l.Levels != nil {
			files = append(files, *l.Levels)
		}
	}
	if len(m.Languages) == 0 || m.MinCoreVersion < 1 {
		t.Fatalf("incomplete manifest %+v", m)
	}
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(strings.TrimPrefix(f.URL, "/content/"))))
		if err != nil {
			t.Fatal(err)
		}
		if pkgcontent.ID(data) != f.ID || len(data) != f.Size {
			t.Errorf("%s: file does not match the manifest", f.URL)
		}
	}
}
