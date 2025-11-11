package levels

import (
	"embed"
	"encoding/json"
	"path/filepath"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
)

//go:embed de/*.json
var levelsDEFS embed.FS

// GetAllLevels returns all available levels
func GetAllLevels() ([]models.Level, error) {
	entries, err := levelsDEFS.ReadDir("de")
	if err != nil {
		return nil, err
	}

	var levels []models.Level
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			data, err := levelsDEFS.ReadFile(filepath.Join("de", entry.Name()))
			if err != nil {
				continue
			}

			var level models.Level
			if err := json.Unmarshal(data, &level); err != nil {
				continue
			}

			levels = append(levels, level)
		}
	}

	return levels, nil
}
