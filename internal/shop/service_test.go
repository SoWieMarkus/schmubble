package shop

import (
	"context"
	"errors"
	"testing"

	shopassets "github.com/SoWieMarkus/schmubble/assets/shop"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
)

func give(t *testing.T, st *store.Store, userID int64, coins int) {
	t.Helper()
	if err := st.AddUserCoins(context.Background(), store.AddUserCoinsParams{Amount: int64(coins), ID: userID}); err != nil {
		t.Fatal(err)
	}
}

func TestUnlock(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	me := storetest.User(t, st, "anna")
	price, _ := shopassets.Price(shopassets.KindSkin, "wood")

	shop, err := s.Get(ctx, me.ID)
	if err != nil {
		t.Fatal(err)
	}
	if shop.Coins != 0 || len(shop.Items) != len(shopassets.Items()) {
		t.Fatalf("new player: %+v", shop)
	}
	for _, it := range shop.Items {
		if it.Owned {
			t.Fatalf("a new player owns nothing, got %+v", it)
		}
	}

	// Not enough coins: nothing changes.
	give(t, st, me.ID, price-1)
	if _, err := s.Unlock(ctx, me.ID, shopassets.KindSkin, "wood"); !errors.Is(err, ErrInsufficientCoins) {
		t.Fatalf("expected insufficient coins, got %v", err)
	}
	if owned, _ := s.OwnedSkins(ctx, me.ID); len(owned) != 0 {
		t.Fatalf("a failed purchase must not unlock, got %v", owned)
	}

	give(t, st, me.ID, 1+3)
	shop, err = s.Unlock(ctx, me.ID, shopassets.KindSkin, "wood")
	if err != nil {
		t.Fatal(err)
	}
	if shop.Coins != 3 {
		t.Fatalf("expected 3 coins left, got %d", shop.Coins)
	}
	for _, it := range shop.Items {
		if it.Owned != (it.Kind == shopassets.KindSkin && it.Name == "wood") {
			t.Errorf("%s %s: owned %v", it.Kind, it.Name, it.Owned)
		}
	}
	if owned, _ := s.OwnedSkins(ctx, me.ID); len(owned) != 1 || owned[0] != "wood" {
		t.Fatalf("owned skins: %v", owned)
	}
	if owned, _ := s.OwnedAvatars(ctx, me.ID); len(owned) != 0 {
		t.Fatalf("owned avatars: %v", owned)
	}

	give(t, st, me.ID, price)
	if _, err := s.Unlock(ctx, me.ID, shopassets.KindSkin, "wood"); !errors.Is(err, ErrAlreadyOwned) {
		t.Fatalf("expected already owned, got %v", err)
	}
	if shop, _ := s.Get(ctx, me.ID); shop.Coins != 3+price {
		t.Fatalf("buying twice must not cost coins, got %d", shop.Coins)
	}
	for _, name := range []string{shopassets.Default, "nope"} {
		if _, err := s.Unlock(ctx, me.ID, shopassets.KindSkin, name); !errors.Is(err, ErrUnknownItem) {
			t.Fatalf("%s: expected unknown item, got %v", name, err)
		}
	}
	if _, err := s.Unlock(ctx, me.ID, shopassets.KindAvatar, "wood"); !errors.Is(err, ErrUnknownItem) {
		t.Fatalf("a skin is not an avatar, got %v", err)
	}
}
