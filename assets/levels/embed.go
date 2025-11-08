package levels

import (
	"embed"
	_ "embed"
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/SoWieMarkus/schmubble/internal/server/domains/level/models"
)

//go:embed data/*.json
var levelsFS embed.FS

// GetLevel returns a level by number
func GetLevel(number int) (*models.Level, error) {
	filename := fmt.Sprintf("level_%03d.json", number)
	data, err := levelsFS.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var level models.Level
	if err := json.Unmarshal(data, &level); err != nil {
		return nil, err
	}

	return &level, nil
}

// GetAllLevels returns all available levels
func GetAllLevels() ([]*models.Level, error) {
	entries, err := levelsFS.ReadDir("data")
	if err != nil {
		return nil, err
	}

	var levels []*models.Level
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			data, err := levelsFS.ReadFile(filepath.Join("data", entry.Name()))
			if err != nil {
				continue
			}

			var level models.Level
			if err := json.Unmarshal(data, &level); err != nil {
				continue
			}

			levels = append(levels, &level)
		}
	}

	return levels, nil
}
