package unlocks

import (
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/avatars"
	"github.com/SoWieMarkus/schmubble/assets/events"
	"github.com/SoWieMarkus/schmubble/assets/skins"
	"github.com/SoWieMarkus/schmubble/pkg/progress"
)

// Every skin and avatar but the default unlocks at a reachable level, and
// nothing else is listed. Skins earned by events are exclusive and never
// unlock with XP.
func TestCatalogMatchesAssets(t *testing.T) {
	t.Parallel()
	check := func(kind Kind, available []string) {
		for _, name := range available {
			level, ok := Level(kind, name)
			if kind == KindSkin && events.IsRewardSkin(name) {
				if ok {
					t.Errorf("skin %s: earned by an event, it must not unlock with XP", name)
				}
				continue
			}
			if name == Default {
				if ok {
					t.Errorf("%s %s: the default is available from the start", kind, name)
				}
				continue
			}
			if !ok || level < 2 || level > progress.MaxLevel {
				t.Errorf("%s %s: needs a level in 2..%d, got %d", kind, name, progress.MaxLevel, level)
			}
		}
		for name := range levels[kind] {
			if !slices.Contains(available, name) {
				t.Errorf("%s %s: listed but there is no such asset", kind, name)
			}
		}
	}
	check(KindSkin, skins.GetAvailableSkins())
	check(KindAvatar, avatars.GetAvailableAvatars())
}

func TestItemsOrder(t *testing.T) {
	t.Parallel()
	items := Items()
	if len(items) != len(levels[KindSkin])+len(levels[KindAvatar]) {
		t.Fatalf("expected every item, got %d", len(items))
	}
	for i := 1; i < len(items); i++ {
		if items[i-1].Level > items[i].Level {
			t.Errorf("%v before %v", items[i-1], items[i])
		}
	}
}

func TestUnlocked(t *testing.T) {
	t.Parallel()
	if got := Unlocked(KindSkin, 1); len(got) != 0 {
		t.Errorf("level 1 has no skins, got %v", got)
	}
	if got := Unlocked(KindSkin, progress.MaxLevel); len(got) != len(levels[KindSkin]) {
		t.Errorf("max level has every skin, got %d", len(got))
	}
	if got := Unlocked(KindAvatar, 5); !slices.Contains(got, "chester") {
		t.Errorf("chester unlocks at level 5, got %v", got)
	}
}
