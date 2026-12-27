package board

import (
	"embed"
	"fmt"
	"slices"
)

// Name of the classic board every game used before presets existed.
const DefaultPreset = "default"

// Boards of levels and daily challenges, in display order. The level generator
// picks from them by seed: changing the list or its order changes its levels.
var presetNames = []string{
	DefaultPreset,
	"diamond",
	"crossroads",
	"donut",
	"islands",
	"gates",
	"blitz",
	"duel",
}

// Boards only games are played on, see match.ModeOf. They are too large for a
// level, which has few words on its board.
var gameOnlyPresetNames = []string{
	"marathon",
}

//go:embed boards/*.board
var presetFiles embed.FS

// Presets lists the names of the boards of levels, the default first.
func Presets() []string {
	return slices.Clone(presetNames)
}

// GamePresets lists the names of the boards a game can be played on, the
// default first.
func GamePresets() []string {
	return slices.Concat(presetNames, gameOnlyPresetNames)
}

// Preset creates a fresh board from a preset name.
func Preset(name string) (*Board, error) {
	if !slices.Contains(GamePresets(), name) {
		return nil, fmt.Errorf("unknown board preset %q", name)
	}
	raw, err := presetFiles.ReadFile("boards/" + name + ".board")
	if err != nil {
		return nil, fmt.Errorf("reading board preset %q: %w", name, err)
	}
	return FromString(string(raw))
}
