package cosmetics

import (
	"embed"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"
)

const skinImageFormat = ".png"

// DefaultSkin is the built-in tile back. It has no image, the website draws
// it in the theme colours.
const DefaultSkin = "default"

//go:embed skins/*.png
var skinsFS embed.FS

var availableSkins = []string{}

func init() {
	entries, err := skinsFS.ReadDir("skins")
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
	filename := fmt.Sprintf("skins/%s%s", name, skinImageFormat)
	data, err := skinsFS.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// SkinExists reports whether name is the default skin or an embedded one.
func SkinExists(name string) bool {
	return name == DefaultSkin || slices.Contains(availableSkins, name)
}

// Get all available skin names, without the default skin
func GetAvailableSkins() []string {
	return availableSkins
}
