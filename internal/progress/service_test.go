package progress

import (
	"context"
	"slices"
	"testing"

	"github.com/SoWieMarkus/schmubble/assets/cosmetics"
	pkgprogress "github.com/SoWieMarkus/schmubble/pkg/progress"
)

type fakeRepo map[int64]int

func (f fakeRepo) XP(_ context.Context, userID int64) (int, error) { return f[userID], nil }

func TestGet(t *testing.T) {
	t.Parallel()
	s := NewService(fakeRepo{1: pkgprogress.TotalFor(5)})
	p, err := s.Get(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if p.Level != 5 {
		t.Fatalf("level %d, want 5", p.Level)
	}
	if len(p.Items) != len(cosmetics.Items()) {
		t.Fatalf("expected every item, got %d", len(p.Items))
	}
	for _, it := range p.Items {
		if it.Unlocked != (it.Level <= 5) {
			t.Errorf("%s %s at level %d: unlocked %v", it.Kind, it.Name, it.Level, it.Unlocked)
		}
	}
}

func TestUnlocked(t *testing.T) {
	t.Parallel()
	s := NewService(fakeRepo{1: 0, 2: pkgprogress.TotalFor(pkgprogress.MaxLevel)})
	ctx := context.Background()
	skins, err := s.UnlockedSkins(ctx, 1)
	if err != nil || len(skins) != 0 {
		t.Fatalf("a new player has no skins, got %v, %v", skins, err)
	}
	avatars, err := s.UnlockedAvatars(ctx, 2)
	if err != nil || !slices.Contains(avatars, "chester") {
		t.Fatalf("max level has every avatar, got %v, %v", avatars, err)
	}
}
