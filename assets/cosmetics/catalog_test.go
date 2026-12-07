package cosmetics_test

import (
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/cosmetics"
	"github.com/SoWieMarkus/schmubble/assets/events"
	"github.com/SoWieMarkus/schmubble/pkg/progress"
)

// This test lives outside the package: package events depends on cosmetics.

// Every skin and avatar but the default unlocks at a reachable level, and
// nothing else is listed. Skins earned by events are exclusive and never
// unlock with XP.
func TestCatalogMatchesAssets(t *testing.T) {
	t.Parallel()
	check := func(kind cosmetics.Kind, available []string) {
		for _, name := range available {
			level, ok := cosmetics.Level(kind, name)
			if kind == cosmetics.KindSkin && events.IsRewardSkin(name) {
				if ok {
					t.Errorf("skin %s: earned by an event, it must not unlock with XP", name)
				}
				continue
			}
			if name == cosmetics.Default {
				if ok {
					t.Errorf("%s %s: the default is available from the start", kind, name)
				}
				continue
			}
			if !ok || level < 2 || level > progress.MaxLevel {
				t.Errorf("%s %s: needs a level in 2..%d, got %d", kind, name, progress.MaxLevel, level)
			}
		}
		for _, it := range cosmetics.Items() {
			if it.Kind != kind {
				continue
			}
			name := it.Name
			if !slices.Contains(available, name) {
				t.Errorf("%s %s: listed but there is no such asset", kind, name)
			}
		}
	}
	check(cosmetics.KindSkin, cosmetics.GetAvailableSkins())
	check(cosmetics.KindAvatar, cosmetics.GetAvailableAvatars())
}

