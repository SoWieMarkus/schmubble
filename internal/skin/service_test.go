package skin

import (
	"context"
	"errors"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/skins"
	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
)

func TestSelect(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	me := storetest.User(t, st, "anna")
	if me.Skin != skins.DefaultSkin {
		t.Fatalf("new users must start with the default skin, got %q", me.Skin)
	}

	u, err := s.Select(ctx, me.ID, "wood")
	if err != nil {
		t.Fatal(err)
	}
	if u.Skin != "wood" {
		t.Fatalf("expected wood, got %q", u.Skin)
	}
	if _, err := s.Select(ctx, me.ID, "nope"); !errors.Is(err, domain.ErrUnknownSkin) {
		t.Fatalf("expected unknown skin, got %v", err)
	}
	if u, err := s.Select(ctx, me.ID, skins.DefaultSkin); err != nil || u.Skin != skins.DefaultSkin {
		t.Fatalf("expected default skin, got %q, %v", u.Skin, err)
	}
}

func TestLockedSkins(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	s.unlocked = func(context.Context, int64) ([]string, error) { return []string{"gold"}, nil }
	me := storetest.User(t, st, "anna")

	if _, err := s.Select(ctx, me.ID, "wood"); !errors.Is(err, domain.ErrSkinLocked) {
		t.Fatalf("expected locked skin, got %v", err)
	}
	if _, err := s.Select(ctx, me.ID, "gold"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Select(ctx, me.ID, skins.DefaultSkin); err != nil {
		t.Fatalf("the default skin is always unlocked: %v", err)
	}

	list, err := s.List(ctx, me.ID)
	if err != nil {
		t.Fatal(err)
	}
	if list[0].Name != skins.DefaultSkin || !list[0].Unlocked {
		t.Fatalf("expected the unlocked default skin first, got %+v", list[0])
	}
	if len(list) != len(skins.GetAvailableSkins())+1 {
		t.Fatalf("expected default plus all embedded skins, got %d", len(list))
	}
	for _, sk := range list[1:] {
		if sk.Unlocked != (sk.Name == "gold") {
			t.Errorf("%s: unexpected unlocked %v", sk.Name, sk.Unlocked)
		}
	}
}
