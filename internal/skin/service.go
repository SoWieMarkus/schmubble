// Package skin lets players pick the design on the back of their tiles.
//
// Whether a player may use a skin is decided in one place, the unlocked
// function of the Service. Today every skin is unlocked for everyone; when
// skins become unlockable only that function has to change.
package skin

import (
	"context"
	"slices"

	"github.com/SoWieMarkus/schmubble/assets/skins"
	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/user"
)

// Skin is a tile back as seen by one player.
type Skin struct {
	Name string
	// Unlocked tells whether the player may select the skin.
	Unlocked bool
}

// UnlockedFunc returns the names of the embedded skins a user owns. The
// default skin is always owned and does not need to be listed.
type UnlockedFunc func(ctx context.Context, userID int64) ([]string, error)

// AllUnlocked gives every user every skin.
func AllUnlocked(context.Context, int64) ([]string, error) {
	return skins.GetAvailableSkins(), nil
}

type Service struct {
	repo     Repository
	unlocked UnlockedFunc
}

func NewService(repo Repository) *Service {
	// Unlocking plugs in here, e.g. a lookup in a user_skins table.
	return &Service{repo: repo, unlocked: AllUnlocked}
}

// List returns all skins, the default first, and which of them the user owns.
func (s *Service) List(ctx context.Context, userID int64) ([]Skin, error) {
	owned, err := s.unlocked(ctx, userID)
	if err != nil {
		return nil, err
	}
	available := skins.GetAvailableSkins()
	list := make([]Skin, 0, len(available)+1)
	list = append(list, Skin{Name: skins.DefaultSkin, Unlocked: true})
	for _, name := range available {
		list = append(list, Skin{Name: name, Unlocked: slices.Contains(owned, name)})
	}
	return list, nil
}

// Select makes name the skin of the user.
func (s *Service) Select(ctx context.Context, userID int64, name string) (user.User, error) {
	if !skins.Exists(name) {
		return user.User{}, domain.ErrUnknownSkin
	}
	if name != skins.DefaultSkin {
		owned, err := s.unlocked(ctx, userID)
		if err != nil {
			return user.User{}, err
		}
		if !slices.Contains(owned, name) {
			return user.User{}, domain.ErrSkinLocked
		}
	}
	return s.repo.UpdateSkin(ctx, userID, name)
}
