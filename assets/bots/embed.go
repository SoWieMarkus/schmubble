package bots

import (
	"embed"
	"encoding/json"
	"path/filepath"
	"strings"

	botmodel "github.com/SoWieMarkus/schmubble/internal/server/domains/bot/models"
)

//go:embed data/*.bot
var botsFS embed.FS

// Get all bots
func GetAllBots() ([]botmodel.Bot, error) {
	entries, err := botsFS.ReadDir("data")
	if err != nil {
		return nil, err
	}

	var allBots []botmodel.Bot

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".bot") {
			continue
		}

		filePath := filepath.Join("data", entry.Name())
		data, err := botsFS.ReadFile(filePath)
		if err != nil {
			return nil, err
		}

		var bot botmodel.Bot
		if err := json.Unmarshal(data, &bot); err != nil {
			return nil, err
		}

		allBots = append(allBots, bot)
	}

	return allBots, nil
}
