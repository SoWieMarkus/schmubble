package skin

import (
	"context"
	"fmt"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/user"
)

type Repository interface {
	UpdateSkin(ctx context.Context, userID int64, name string) (user.User, error)
}

type SQLRepository struct {
	st *store.Store
}

func NewRepository(st *store.Store) *SQLRepository {
	return &SQLRepository{st: st}
}

func (r *SQLRepository) UpdateSkin(ctx context.Context, userID int64, name string) (user.User, error) {
	u, err := r.st.UpdateUserSkin(ctx, store.UpdateUserSkinParams{ID: userID, Skin: name})
	if store.IsNotFound(err) {
		return user.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return user.User{}, fmt.Errorf("update skin: %w", err)
	}
	return user.FromStore(u), nil
}
