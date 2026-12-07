// Package progress tells players their experience points (XP), their level
// and which skins and avatars it unlocks. XP is earned with medals in levels
// (internal/level) and with completed games (internal/game); the curve and
// the rules live in pkg/progress, the unlock levels in assets/cosmetics.
package progress

import (
	"context"

	"github.com/SoWieMarkus/schmubble/assets/cosmetics"
	pkgprogress "github.com/SoWieMarkus/schmubble/pkg/progress"
)

// Item is an unlockable item as seen by one player.
type Item struct {
	cosmetics.Item
	Unlocked bool
}

// Progress is where a player stands and what their level unlocks.
type Progress struct {
	pkgprogress.Info
	Items []Item
}

type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Get returns the XP and level of userID and every unlockable item.
func (s *Service) Get(ctx context.Context, userID int64) (Progress, error) {
	xp, err := s.repo.XP(ctx, userID)
	if err != nil {
		return Progress{}, err
	}
	info := pkgprogress.Level(xp)
	catalog := cosmetics.Items()
	items := make([]Item, len(catalog))
	for i, it := range catalog {
		items[i] = Item{Item: it, Unlocked: it.Level <= info.Level}
	}
	return Progress{Info: info, Items: items}, nil
}

func (s *Service) unlocked(ctx context.Context, userID int64, kind cosmetics.Kind) ([]string, error) {
	xp, err := s.repo.XP(ctx, userID)
	if err != nil {
		return nil, err
	}
	return cosmetics.Unlocked(kind, pkgprogress.Level(xp).Level), nil
}

// UnlockedSkins returns the skins the level of userID unlocks. It is the
// skin.UnlockedFunc.
func (s *Service) UnlockedSkins(ctx context.Context, userID int64) ([]string, error) {
	return s.unlocked(ctx, userID, cosmetics.KindSkin)
}

// UnlockedAvatars returns the avatars the level of userID unlocks. It is
// the user.UnlockedFunc.
func (s *Service) UnlockedAvatars(ctx context.Context, userID int64) ([]string, error) {
	return s.unlocked(ctx, userID, cosmetics.KindAvatar)
}
