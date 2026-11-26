package shop

import (
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/avatars"
	"github.com/SoWieMarkus/schmubble/assets/skins"
)

// Every skin and avatar but the default is for sale, and nothing else is.
func TestCatalogMatchesAssets(t *testing.T) {
	t.Parallel()
	check := func(kind Kind, available []string) {
		for _, name := range available {
			price, ok := Price(kind, name)
			if name == Default {
				if ok {
					t.Errorf("%s %s: the default is free", kind, name)
				}
				continue
			}
			if !ok || price <= 0 {
				t.Errorf("%s %s: missing a positive price, got %d", kind, name, price)
			}
		}
		for name := range prices[kind] {
			if !slices.Contains(available, name) {
				t.Errorf("%s %s: priced but there is no such asset", kind, name)
			}
		}
	}
	check(KindSkin, skins.GetAvailableSkins())
	check(KindAvatar, avatars.GetAvailableAvatars())
}

func TestItemsOrder(t *testing.T) {
	t.Parallel()
	items := Items()
	if len(items) != len(prices[KindSkin])+len(prices[KindAvatar]) {
		t.Fatalf("expected every priced item, got %d", len(items))
	}
	for i := 1; i < len(items); i++ {
		a, b := items[i-1], items[i]
		if a.Kind == b.Kind && (a.Price > b.Price || a.Price == b.Price && a.Name > b.Name) {
			t.Errorf("%v before %v", a, b)
		}
		if a.Kind == KindAvatar && b.Kind == KindSkin {
			t.Errorf("skins must come first")
		}
	}
}
