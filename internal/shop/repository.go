package shop

import (
	"context"
	"fmt"
	"time"

	shopassets "github.com/SoWieMarkus/schmubble/assets/shop"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
)

type Repository interface {
	// Coins returns the balance of a user.
	Coins(ctx context.Context, userID int64) (int, error)
	// Owned lists the names of the items of kind a user bought.
	Owned(ctx context.Context, userID int64, kind shopassets.Kind) ([]string, error)
	// Unlock takes the price from the coins of the user and gives them the
	// item: both or neither.
	Unlock(ctx context.Context, userID int64, item shopassets.Item, now time.Time) error
}

type SQLRepository struct {
	st *store.Store
}

func NewRepository(st *store.Store) *SQLRepository {
	return &SQLRepository{st: st}
}

func (r *SQLRepository) Coins(ctx context.Context, userID int64) (int, error) {
	coins, err := r.st.GetUserCoins(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("get coins: %w", err)
	}
	return int(coins), nil
}

func (r *SQLRepository) Owned(ctx context.Context, userID int64, kind shopassets.Kind) ([]string, error) {
	rows, err := r.st.ListUserUnlocks(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list unlocks: %w", err)
	}
	names := []string{}
	for _, row := range rows {
		if row.Kind == string(kind) {
			names = append(names, row.Name)
		}
	}
	return names, nil
}

func (r *SQLRepository) Unlock(ctx context.Context, userID int64, item shopassets.Item, now time.Time) error {
	return r.st.InTx(ctx, func(q *store.Queries) error {
		n, err := q.CreateUserUnlock(ctx, store.CreateUserUnlockParams{
			UserID:     userID,
			Kind:       string(item.Kind),
			Name:       item.Name,
			Price:      int64(item.Price),
			UnlockedAt: now,
		})
		if err != nil {
			return fmt.Errorf("create unlock: %w", err)
		}
		if n == 0 {
			return ErrAlreadyOwned
		}
		n, err = q.SpendUserCoins(ctx, store.SpendUserCoinsParams{Amount: int64(item.Price), ID: userID})
		if err != nil {
			return fmt.Errorf("spend coins: %w", err)
		}
		if n == 0 {
			// Returning an error rolls back the unlock.
			return ErrInsufficientCoins
		}
		return nil
	})
}
