package cosmetics

import (
	"embed"
	"fmt"
	"log/slog"
	"path/filepath"
)

var avatarImageFormat = ".jpg"

//go:embed avatars/*.jpg
var avatarsFS embed.FS

var availableAvatars = []string{}

func init() {
	entries, err := avatarsFS.ReadDir("avatars")
	if err != nil {
		panic("failed to read embedded avatars: " + err.Error())
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || filepath.Ext(name) != avatarImageFormat {
			slog.Warn("Unknown avatar asset", "name", name)
			continue
		}
		nameWithoutExt := name[0 : len(name)-len(avatarImageFormat)]
		availableAvatars = append(availableAvatars, nameWithoutExt)
	}
}

// Get avatar by name
func GetAvatar(name string) ([]byte, error) {
	filename := fmt.Sprintf("avatars/%s%s", name, avatarImageFormat)
	data, err := avatarsFS.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// Get a list of all available avatar names
func GetAvailableAvatars() []string {
	return availableAvatars
}
