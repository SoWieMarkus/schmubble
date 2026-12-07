package cosmetics

import (
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/pkg/progress"
)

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
