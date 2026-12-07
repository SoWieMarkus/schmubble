// Package user serves public profiles, the user search and profile changes
// of the logged in account.
package user

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/SoWieMarkus/gokit/apperr"

	"github.com/SoWieMarkus/schmubble/assets/cosmetics"
)

// searchLimit caps the number of search results.
const searchLimit = 20

// Relation describes how the viewer relates to another user.
type Relation string

const (
	RelationSelf     Relation = "self"
	RelationNone     Relation = "none"
	RelationFriends  Relation = "friends"
	RelationIncoming Relation = "incoming" // they sent the viewer a request
	RelationOutgoing Relation = "outgoing" // the viewer sent them a request
)

// User is a public account.
type User struct {
	ID          int64
	Username    string
	DisplayName string
	Avatar      string
	Skin        string
	Locale      string
	CreatedAt   time.Time
	// Total experience points, the level is computed from them.
	XP int
}

// Profile is a user as seen by the viewer.
type Profile struct {
	User
	Relation Relation
	Stats    Stats
}

// Stats summarizes the finished games of a user.
type Stats struct {
	GamesFinished int
	GamesWon      int
	BestGameScore int
	// Highest scoring move and its main word.
	BestMoveScore int
	BestMoveWord  string
	// Daily challenge streak: days in a row and the longest ever.
	StreakCurrent int
	StreakLongest int
}

// StreakFunc returns the daily challenge streak of a user: the days played
// in a row and the longest streak ever.
type StreakFunc func(ctx context.Context, userID int64) (current, longest int, err error)

// ProfileChange replaces the editable profile fields.
type ProfileChange struct {
	DisplayName string
	Avatar      string
	Locale      string
}

// DefaultAvatar is free for everyone.
const DefaultAvatar = "default"

// UnlockedFunc returns the names of the avatars a user owns. The default
// avatar is always owned and does not need to be listed.
type UnlockedFunc func(ctx context.Context, userID int64) ([]string, error)

// AllUnlocked gives every user every avatar.
func AllUnlocked(context.Context, int64) ([]string, error) {
	return cosmetics.GetAvailableAvatars(), nil
}

type Service struct {
	repo     Repository
	unlocked UnlockedFunc
	streak   StreakFunc
}

// NewService creates the service. unlocked decides which avatars a user may
// pick, see internal/progress.
func NewService(repo Repository, unlocked UnlockedFunc) *Service {
	return &Service{repo: repo, unlocked: unlocked}
}

// SetStreak adds the daily challenge streak to profiles (internal/daily).
func (s *Service) SetStreak(fn StreakFunc) {
	s.streak = fn
}

// Profile looks up a user by username and adds the viewer's relation.
func (s *Service) Profile(ctx context.Context, viewerID int64, username string) (Profile, error) {
	u, err := s.repo.UserByUsername(ctx, username)
	if err != nil {
		return Profile{}, err
	}
	relation, err := s.relation(ctx, viewerID, u.ID)
	if err != nil {
		return Profile{}, err
	}
	stats, err := s.repo.Stats(ctx, u.ID)
	if err != nil {
		return Profile{}, err
	}
	if s.streak != nil {
		if stats.StreakCurrent, stats.StreakLongest, err = s.streak(ctx, u.ID); err != nil {
			return Profile{}, err
		}
	}
	return Profile{User: u, Relation: relation, Stats: stats}, nil
}

// TouchLastSeen records that a user was just connected.
func (s *Service) TouchLastSeen(ctx context.Context, userID int64) error {
	return s.repo.TouchLastSeen(ctx, userID, time.Now().UTC())
}

// Search finds users whose username or display name starts with query.
func (s *Service) Search(ctx context.Context, viewerID int64, query string) ([]Profile, error) {
	query = strings.TrimSpace(query)
	// LIKE wildcards in the query would match more than the user typed.
	query = strings.NewReplacer("%", "", "_", "").Replace(query)
	if query == "" {
		return []Profile{}, nil
	}
	users, err := s.repo.Search(ctx, viewerID, query+"%", searchLimit)
	if err != nil {
		return nil, err
	}
	profiles := make([]Profile, len(users))
	for i, u := range users {
		relation, err := s.relation(ctx, viewerID, u.ID)
		if err != nil {
			return nil, err
		}
		profiles[i] = Profile{User: u, Relation: relation}
	}
	return profiles, nil
}

// UpdateProfile changes display name, avatar and locale of the viewer.
// currentAvatar is the avatar the viewer has now. It may be kept even when it
// is not unlocked, so an avatar picked before it was locked stays.
func (s *Service) UpdateProfile(ctx context.Context, userID int64, currentAvatar string, change ProfileChange) (User, error) {
	change.DisplayName = strings.TrimSpace(change.DisplayName)
	if change.DisplayName == "" {
		return User{}, apperr.Invalid("display_name_empty", "the display name must not be empty")
	}
	if !slices.Contains(cosmetics.GetAvailableAvatars(), change.Avatar) {
		return User{}, ErrUnknownAvatar
	}
	if change.Avatar != DefaultAvatar && change.Avatar != currentAvatar {
		owned, err := s.unlocked(ctx, userID)
		if err != nil {
			return User{}, err
		}
		if !slices.Contains(owned, change.Avatar) {
			return User{}, ErrAvatarLocked
		}
	}
	return s.repo.UpdateProfile(ctx, userID, change)
}

func (s *Service) relation(ctx context.Context, viewerID, otherID int64) (Relation, error) {
	if viewerID == otherID {
		return RelationSelf, nil
	}
	f, found, err := s.repo.Friendship(ctx, viewerID, otherID)
	if err != nil || !found {
		return RelationNone, err
	}
	switch {
	case f.Status == "accepted":
		return RelationFriends, nil
	case f.RequestedBy == viewerID:
		return RelationOutgoing, nil
	default:
		return RelationIncoming, nil
	}
}
