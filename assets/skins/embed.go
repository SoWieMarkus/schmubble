package skins

import (
	"embed"
	"fmt"
	"log/slog"
	"path/filepath"
)

const skinImageFormat = ".png"

//go:embed images/*.png
var levelsFS embed.FS

var availableSkins = []string{}

func init() {
	entries, err := levelsFS.ReadDir("images")
	if err != nil {
		panic("failed to read embedded skins: " + err.Error())
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || filepath.Ext(name) != skinImageFormat {
			slog.Warn("Unknown skin asset", "name", name)
			continue
		}
		nameWithoutExt := name[0 : len(name)-len(skinImageFormat)]
		availableSkins = append(availableSkins, nameWithoutExt)
	}
}

// Get a skin by name
func GetSkin(name string) ([]byte, error) {
	filename := fmt.Sprintf("images/%s%s", name, skinImageFormat)
	data, err := levelsFS.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// Get all available skin names
func GetAvailableSkins() []string {
	return availableSkins
}
