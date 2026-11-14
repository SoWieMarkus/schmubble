package board

import (
	"embed"
	"fmt"
)

// Name of the classic board every game used before presets existed.
const DefaultPreset = "default"

// Boards players can choose from when they start a game, in display order.
var presetNames = []string{
	DefaultPreset,
	"diamond",
	"crossroads",
	"donut",
	"islands",
	"pinwheel",
	"blitz",
	"duel",
}

//go:embed boards/*.board
var presetFiles embed.FS

// Presets lists the names of the selectable boards, the default first.
func Presets() []string {
	return append([]string(nil), presetNames...)
}

// Preset creates a fresh board from a preset name.
func Preset(name string) (*Board, error) {
	known := false
	for _, n := range presetNames {
		if n == name {
			known = true
			break
		}
	}
	if !known {
		return nil, fmt.Errorf("unknown board preset %q", name)
	}
	raw, err := presetFiles.ReadFile("boards/" + name + ".board")
	if err != nil {
		return nil, fmt.Errorf("reading board preset %q: %w", name, err)
	}
	return FromString(string(raw))
}
