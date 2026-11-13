package user

import (
	"context"
	"fmt"

	"github.com/SoWieMarkus/schmubble/new/internal/domain"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/store"
)

// Friendship is the minimal view on a friendship the user package needs.
type Friendship struct {
	Status      string
	RequestedBy int64
}

type Repository interface {
	UserByUsername(ctx context.Context, username string) (User, error)
	Search(ctx context.Context, excludeID int64, pattern string, limit int64) ([]User, error)
	UpdateProfile(ctx context.Context, userID int64, change ProfileChange) (User, error)
	Friendship(ctx context.Context, a, b int64) (Friendship, bool, error)
}

type SQLRepository struct {
	st *store.Store
}

func NewRepository(st *store.Store) *SQLRepository {
	return &SQLRepository{st: st}
}

func (r *SQLRepository) UserByUsername(ctx context.Context, username string) (User, error) {
	u, err := r.st.GetUserByUsername(ctx, username)
	if store.IsNotFound(err) {
		return User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("get user: %w", err)
	}
	return FromStore(u), nil
}

func (r *SQLRepository) Search(ctx context.Context, excludeID int64, pattern string, limit int64) ([]User, error) {
	rows, err := r.st.SearchUsers(ctx, store.SearchUsersParams{ExcludeID: excludeID, Pattern: pattern, Lim: limit})
	if err != nil {
		return nil, fmt.Errorf("search users: %w", err)
	}
	users := make([]User, len(rows))
	for i, row := range rows {
		users[i] = FromStore(row)
	}
	return users, nil
}

func (r *SQLRepository) UpdateProfile(ctx context.Context, userID int64, change ProfileChange) (User, error) {
	u, err := r.st.UpdateUserProfile(ctx, store.UpdateUserProfileParams{
		ID:          userID,
		DisplayName: change.DisplayName,
		Avatar:      change.Avatar,
		Locale:      change.Locale,
	})
	if store.IsNotFound(err) {
		return User{}, domain.ErrUserNotFound
	}
	if err != nil {
		return User{}, fmt.Errorf("update profile: %w", err)
	}
	return FromStore(u), nil
}

func (r *SQLRepository) Friendship(ctx context.Context, a, b int64) (Friendship, bool, error) {
	low, high := min(a, b), max(a, b)
	f, err := r.st.GetFriendship(ctx, store.GetFriendshipParams{UserLow: low, UserHigh: high})
	if store.IsNotFound(err) {
		return Friendship{}, false, nil
	}
	if err != nil {
		return Friendship{}, false, fmt.Errorf("get friendship: %w", err)
	}
	return Friendship{Status: f.Status, RequestedBy: f.RequestedBy}, true, nil
}

// FromStore converts a database row. Other packages that join users use it
// to build the same public view.
func FromStore(u store.User) User {
	return User{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Avatar:      u.Avatar,
		Locale:      u.Locale,
		CreatedAt:   u.CreatedAt,
	}
}
