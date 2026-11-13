package friend

import (
	"context"
	"fmt"
	"time"

	"github.com/SoWieMarkus/schmubble/new/internal/domain"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/new/internal/user"
)

type Repository interface {
	UserByUsername(ctx context.Context, username string) (user.User, error)
	Get(ctx context.Context, a, b int64) (Relation, bool, error)
	List(ctx context.Context, userID int64) ([]Relation, error)
	CreateRequest(ctx context.Context, from, to int64, now time.Time) error
	Accept(ctx context.Context, me, requester int64, now time.Time) error
	Delete(ctx context.Context, a, b int64) error
	FriendIDs(ctx context.Context, userID int64) ([]int64, error)
}

type SQLRepository struct {
	st *store.Store
}

func NewRepository(st *store.Store) *SQLRepository {
	return &SQLRepository{st: st}
}

// pair orders two user ids the way the friendships table stores them.
func pair(a, b int64) (low, high int64) {
	return min(a, b), max(a, b)
}

func (r *SQLRepository) UserByUsername(ctx context.Context, username string) (user.User, error) {
	u, err := r.st.GetUserByUsername(ctx, username)
	if store.IsNotFound(err) {
		return user.User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return user.User{}, fmt.Errorf("get user: %w", err)
	}
	return user.FromStore(u), nil
}

func (r *SQLRepository) Get(ctx context.Context, a, b int64) (Relation, bool, error) {
	low, high := pair(a, b)
	f, err := r.st.GetFriendship(ctx, store.GetFriendshipParams{UserLow: low, UserHigh: high})
	if store.IsNotFound(err) {
		return Relation{}, false, nil
	}
	if err != nil {
		return Relation{}, false, fmt.Errorf("get friendship: %w", err)
	}
	return Relation{Status: f.Status, RequestedBy: f.RequestedBy, CreatedAt: f.CreatedAt, RespondedAt: f.RespondedAt}, true, nil
}

func (r *SQLRepository) List(ctx context.Context, userID int64) ([]Relation, error) {
	rows, err := r.st.ListFriendships(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list friendships: %w", err)
	}
	relations := make([]Relation, len(rows))
	for i, row := range rows {
		relations[i] = Relation{
			Other:       user.FromStore(row.User),
			Status:      row.Friendship.Status,
			RequestedBy: row.Friendship.RequestedBy,
			CreatedAt:   row.Friendship.CreatedAt,
			RespondedAt: row.Friendship.RespondedAt,
		}
	}
	return relations, nil
}

func (r *SQLRepository) CreateRequest(ctx context.Context, from, to int64, now time.Time) error {
	low, high := pair(from, to)
	_, err := r.st.CreateFriendRequest(ctx, store.CreateFriendRequestParams{UserLow: low, UserHigh: high, RequestedBy: from, Now: now})
	if store.IsUniqueViolation(err) {
		// Lost a race against a request in the other direction.
		return domain.ErrFriendRequestExists
	}
	if store.IsForeignKeyViolation(err) {
		return domain.ErrUserNotFound
	}
	if err != nil {
		return fmt.Errorf("create friend request: %w", err)
	}
	return nil
}

func (r *SQLRepository) Accept(ctx context.Context, me, requester int64, now time.Time) error {
	low, high := pair(me, requester)
	n, err := r.st.AcceptFriendRequest(ctx, store.AcceptFriendRequestParams{UserLow: low, UserHigh: high, AcceptedBy: me, Now: &now})
	if err != nil {
		return fmt.Errorf("accept friend request: %w", err)
	}
	if n == 0 {
		return domain.ErrFriendRequestMissing
	}
	return nil
}

func (r *SQLRepository) Delete(ctx context.Context, a, b int64) error {
	low, high := pair(a, b)
	n, err := r.st.DeleteFriendship(ctx, store.DeleteFriendshipParams{UserLow: low, UserHigh: high})
	if err != nil {
		return fmt.Errorf("delete friendship: %w", err)
	}
	if n == 0 {
		return domain.ErrFriendshipNotFound
	}
	return nil
}

func (r *SQLRepository) FriendIDs(ctx context.Context, userID int64) ([]int64, error) {
	ids, err := r.st.ListFriendIDs(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list friend ids: %w", err)
	}
	return ids, nil
}
