package progress

import (
	"context"
	"fmt"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
)

type Repository interface {
	// XP returns the total XP of a user.
	XP(ctx context.Context, userID int64) (int, error)
}

type SQLRepository struct {
	st *store.Store
}

func NewRepository(st *store.Store) *SQLRepository {
	return &SQLRepository{st: st}
}

func (r *SQLRepository) XP(ctx context.Context, userID int64) (int, error) {
	xp, err := r.st.GetUserXP(ctx, userID)
	if err != nil {
		return 0, fmt.Errorf("get xp: %w", err)
	}
	return int(xp), nil
}
