package user

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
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
	Stats(ctx context.Context, userID int64) (Stats, error)
	TouchLastSeen(ctx context.Context, userID int64, now time.Time) error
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

func (r *SQLRepository) Stats(ctx context.Context, userID int64) (Stats, error) {
	row, err := r.st.GetUserGameStats(ctx, &userID)
	if err != nil {
		return Stats{}, fmt.Errorf("get game stats: %w", err)
	}
	stats := Stats{GamesFinished: int(row.GamesFinished), GamesWon: int(row.GamesWon), BestGameScore: int(row.BestGameScore)}
	best, err := r.st.GetUserBestMove(ctx, &userID)
	if store.IsNotFound(err) {
		return stats, nil
	}
	if err != nil {
		return Stats{}, fmt.Errorf("get best move: %w", err)
	}
	stats.BestMoveScore = int(best.Score)
	var words []struct {
		Word string `json:"word"`
	}
	if err := json.Unmarshal([]byte(best.Words), &words); err == nil && len(words) > 0 {
		stats.BestMoveWord = words[0].Word
	}
	return stats, nil
}

func (r *SQLRepository) TouchLastSeen(ctx context.Context, userID int64, now time.Time) error {
	if err := r.st.TouchUserLastSeen(ctx, store.TouchUserLastSeenParams{ID: userID, Now: now}); err != nil {
		return fmt.Errorf("touch last seen: %w", err)
	}
	return nil
}

// FromStore converts a database row. Other packages that join users use it
// to build the same public view.
func FromStore(u store.User) User {
	return User{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		Avatar:      u.Avatar,
		Skin:        u.Skin,
		Locale:      u.Locale,
		CreatedAt:   u.CreatedAt,
	}
}
