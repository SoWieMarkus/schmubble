// Package cosmetics holds what players wear: the avatars (avatars/*.jpg), the
// skins on the back of the tiles (skins/*.png) and the level at which players
// unlock each of them (unlocks.json, see pkg/progress). The default skin and
// avatar are available from the start and not listed in unlocks.json.
package cosmetics

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"math"
	"slices"
	"sort"
	"strings"
)

// Kind is what an item changes: the back of the tiles or the avatar.
type Kind string

const (
	KindSkin   Kind = "skin"
	KindAvatar Kind = "avatar"
)

// Default is the name of the skin and avatar everybody has.
const Default = "default"

// Item is something a player unlocks by reaching Level.
type Item struct {
	Kind  Kind
	Name  string
	Level int
}

//go:embed unlocks.json
var unlocksJSON []byte

var levels = map[Kind]map[string]int{}

func init() {
	var file struct {
		Skins   map[string]int `json:"skins"`
		Avatars map[string]int `json:"avatars"`
	}
	if err := json.Unmarshal(unlocksJSON, &file); err != nil {
		panic("failed to read unlock levels: " + err.Error())
	}
	levels[KindSkin] = file.Skins
	levels[KindAvatar] = file.Avatars
}

// Level returns the level that unlocks an item. ok is false for the
// defaults and for items that cannot be unlocked.
func Level(kind Kind, name string) (level int, ok bool) {
	level, ok = levels[kind][name]
	return level, ok
}

// SortByLevel sorts names of kind in place: the default first, then by the
// level that unlocks them, then by name ignoring case. Items no level unlocks
// (such as event rewards) come last.
func SortByLevel(kind Kind, names []string) {
	rank := func(name string) int {
		if name == Default {
			return -1
		}
		if level, ok := Level(kind, name); ok {
			return level
		}
		return math.MaxInt
	}
	slices.SortStableFunc(names, func(a, b string) int {
		if c := cmp.Compare(rank(a), rank(b)); c != 0 {
			return c
		}
		return cmp.Compare(strings.ToLower(a), strings.ToLower(b))
	})
}

// Unlocked returns the names of the items of kind a player at level has,
// without the default.
func Unlocked(kind Kind, level int) []string {
	var names []string
	for _, it := range Items() {
		if it.Kind == kind && it.Level <= level {
			names = append(names, it.Name)
		}
	}
	return names
}

// Items lists every unlockable item by level, then skins before avatars,
// then by name.
func Items() []Item {
	var items []Item
	for _, kind := range []Kind{KindSkin, KindAvatar} {
		for name, level := range levels[kind] {
			items = append(items, Item{Kind: kind, Name: name, Level: level})
		}
	}
	sort.Slice(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.Level != b.Level {
			return a.Level < b.Level
		}
		if a.Kind != b.Kind {
			return a.Kind == KindSkin
		}
		return a.Name < b.Name
	})
	return items
}
