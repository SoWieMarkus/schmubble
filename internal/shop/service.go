// Package shop lets players spend the coins they earn with medals in levels
// (see internal/level) on skins and avatars. The prices come from
// assets/shop; the default skin and avatar are free for everyone.
package shop

import (
	"context"
	"slices"
	"time"

	shopassets "github.com/SoWieMarkus/schmubble/assets/shop"
)

// Item is an item for sale as seen by one player.
type Item struct {
	shopassets.Item
	Owned bool
}

// Shop is the balance of a player and everything for sale.
type Shop struct {
	Coins int
	Items []Item
}

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo, now: func() time.Time { return time.Now().UTC() }}
}

// Get returns the balance of userID and every item for sale with whether
// they own it.
func (s *Service) Get(ctx context.Context, userID int64) (Shop, error) {
	coins, err := s.repo.Coins(ctx, userID)
	if err != nil {
		return Shop{}, err
	}
	owned := map[shopassets.Kind][]string{}
	for _, kind := range []shopassets.Kind{shopassets.KindSkin, shopassets.KindAvatar} {
		if owned[kind], err = s.repo.Owned(ctx, userID, kind); err != nil {
			return Shop{}, err
		}
	}
	catalog := shopassets.Items()
	items := make([]Item, len(catalog))
	for i, it := range catalog {
		items[i] = Item{Item: it, Owned: slices.Contains(owned[it.Kind], it.Name)}
	}
	return Shop{Coins: coins, Items: items}, nil
}

// Unlock buys an item for userID and returns the shop afterwards.
func (s *Service) Unlock(ctx context.Context, userID int64, kind shopassets.Kind, name string) (Shop, error) {
	price, ok := shopassets.Price(kind, name)
	if !ok {
		return Shop{}, ErrUnknownItem
	}
	item := shopassets.Item{Kind: kind, Name: name, Price: price}
	if err := s.repo.Unlock(ctx, userID, item, s.now()); err != nil {
		return Shop{}, err
	}
	return s.Get(ctx, userID)
}

// OwnedSkins returns the skins userID bought. It is the skin.UnlockedFunc.
func (s *Service) OwnedSkins(ctx context.Context, userID int64) ([]string, error) {
	return s.repo.Owned(ctx, userID, shopassets.KindSkin)
}

// OwnedAvatars returns the avatars userID bought. It is the
// user.UnlockedFunc.
func (s *Service) OwnedAvatars(ctx context.Context, userID int64) ([]string, error) {
	return s.repo.Owned(ctx, userID, shopassets.KindAvatar)
}
