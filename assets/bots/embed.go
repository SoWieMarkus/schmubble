package bots

import (
	"embed"
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/SoWieMarkus/schmubble/internal/server/models"
)

//go:embed data/*.bot
var botsFS embed.FS

// Get all bots
func GetAllBots() ([]models.Bot, error) {
	entries, err := botsFS.ReadDir("data")
	if err != nil {
		return nil, err
	}

	var allBots []models.Bot

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".bot") {
			continue
		}

		filePath := filepath.Join("data", entry.Name())
		data, err := botsFS.ReadFile(filePath)
		if err != nil {
			return nil, err
		}

		var bot models.Bot
		if err := json.Unmarshal(data, &bot); err != nil {
			return nil, err
		}

		allBots = append(allBots, bot)
	}

	return allBots, nil
}
