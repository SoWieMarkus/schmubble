// Package skin lets players pick the design on the back of their tiles.
//
// Whether a player may use a skin is decided in one place, the unlocked
// function of the Service: the skins the level of the player unlocks
// (internal/progress) and the skins earned in events (internal/daily). The
// default skin is available to everyone. Event skins are exclusive: players
// who do not own one do not even see it.
package skin

import (
	"context"
	"slices"

	"github.com/SoWieMarkus/schmubble/assets/events"
	"github.com/SoWieMarkus/schmubble/assets/skins"
	"github.com/SoWieMarkus/schmubble/assets/unlocks"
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

// Combine returns an UnlockedFunc that owns the skins of every one of fns.
func Combine(fns ...UnlockedFunc) UnlockedFunc {
	return func(ctx context.Context, userID int64) ([]string, error) {
		var owned []string
		for _, fn := range fns {
			names, err := fn(ctx, userID)
			if err != nil {
				return nil, err
			}
			for _, n := range names {
				if !slices.Contains(owned, n) {
					owned = append(owned, n)
				}
			}
		}
		return owned, nil
	}
}

// AllUnlocked gives every user every skin.
func AllUnlocked(context.Context, int64) ([]string, error) {
	return skins.GetAvailableSkins(), nil
}

type Service struct {
	repo     Repository
	unlocked UnlockedFunc
	// exclusive reports whether a skin is hidden from players who do not
	// own it.
	exclusive func(name string) bool
}

func NewService(repo Repository, unlocked UnlockedFunc) *Service {
	return &Service{repo: repo, unlocked: unlocked, exclusive: events.IsRewardSkin}
}

// List returns all skins, the default first, then by the level that unlocks
// them, and which of them the user owns. Exclusive event skins are only
// listed for users who own them, at the end.
func (s *Service) List(ctx context.Context, userID int64) ([]Skin, error) {
	owned, err := s.unlocked(ctx, userID)
	if err != nil {
		return nil, err
	}
	available := slices.Clone(skins.GetAvailableSkins())
	unlocks.SortByLevel(unlocks.KindSkin, available)
	list := make([]Skin, 0, len(available)+1)
	list = append(list, Skin{Name: skins.DefaultSkin, Unlocked: true})
	for _, name := range available {
		ownsIt := slices.Contains(owned, name)
		if !ownsIt && s.exclusive(name) {
			continue
		}
		list = append(list, Skin{Name: name, Unlocked: ownsIt})
	}
	return list, nil
}

// Select makes name the skin of the user.
func (s *Service) Select(ctx context.Context, userID int64, name string) (user.User, error) {
	if !skins.Exists(name) {
		return user.User{}, ErrUnknown
	}
	if name != skins.DefaultSkin {
		owned, err := s.unlocked(ctx, userID)
		if err != nil {
			return user.User{}, err
		}
		if !slices.Contains(owned, name) {
			return user.User{}, ErrLocked
		}
	}
	return s.repo.UpdateSkin(ctx, userID, name)
}
