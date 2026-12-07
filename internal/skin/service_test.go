package skin

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/skins"
	"github.com/SoWieMarkus/schmubble/assets/unlocks"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
)

func TestSelect(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st), AllUnlocked)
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
	if _, err := s.Select(ctx, me.ID, "nope"); !errors.Is(err, ErrUnknown) {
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
	s := NewService(NewRepository(st), func(context.Context, int64) ([]string, error) { return []string{"gold"}, nil })
	me := storetest.User(t, st, "anna")

	if _, err := s.Select(ctx, me.ID, "wood"); !errors.Is(err, ErrLocked) {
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
	visible := 0
	for _, name := range skins.GetAvailableSkins() {
		if !s.exclusive(name) || name == "gold" {
			visible++
		}
	}
	if len(list) != visible+1 {
		t.Fatalf("expected default plus all non-exclusive embedded skins, got %d want %d", len(list), visible+1)
	}
	for _, sk := range list[1:] {
		if sk.Unlocked != (sk.Name == "gold") {
			t.Errorf("%s: unexpected unlocked %v", sk.Name, sk.Unlocked)
		}
	}

	// The skins follow the level that unlocks them, skins without one last.
	previous := 0
	for _, sk := range list[1:] {
		level, ok := unlocks.Level(unlocks.KindSkin, sk.Name)
		if !ok {
			level = math.MaxInt
		}
		if level < previous {
			t.Fatalf("%s (level %d) listed after level %d", sk.Name, level, previous)
		}
		previous = level
	}
}

func TestExclusiveSkinsAreHidden(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	owned := []string{}
	s := NewService(NewRepository(st), func(context.Context, int64) ([]string, error) { return owned, nil })
	s.exclusive = func(name string) bool { return name == "wood" }
	me := storetest.User(t, st, "anna")

	listed := func() map[string]bool {
		list, err := s.List(ctx, me.ID)
		if err != nil {
			t.Fatal(err)
		}
		names := map[string]bool{}
		for _, sk := range list {
			names[sk.Name] = sk.Unlocked
		}
		return names
	}
	if names := listed(); names["wood"] || len(names) != len(skins.GetAvailableSkins()) {
		t.Fatalf("an exclusive skin is hidden until owned: %v", names)
	}
	if _, err := s.Select(ctx, me.ID, "wood"); !errors.Is(err, ErrLocked) {
		t.Fatalf("expected locked, got %v", err)
	}
	owned = []string{"wood"}
	if unlocked, ok := listed()["wood"]; !ok || !unlocked {
		t.Fatal("an owned exclusive skin is listed")
	}
	if _, err := s.Select(ctx, me.ID, "wood"); err != nil {
		t.Fatal(err)
	}
}

func TestCombine(t *testing.T) {
	t.Parallel()
	a := func(context.Context, int64) ([]string, error) { return []string{"wood", "gold"}, nil }
	b := func(context.Context, int64) ([]string, error) { return []string{"gold", "rose"}, nil }
	got, err := Combine(a, b)(context.Background(), 1)
	if err != nil || len(got) != 3 {
		t.Fatalf("expected wood, gold, rose: %v %v", got, err)
	}
}
