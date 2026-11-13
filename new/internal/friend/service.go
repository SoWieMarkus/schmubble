// Package friend manages friend requests and friendships.
//
// Every pair of users has at most one relation: a pending request or an
// accepted friendship. Sending a request to someone who already sent you one
// accepts theirs. Removing a relation covers declining, cancelling and
// unfriending.
package friend

import (
	"context"
	"strings"
	"time"

	"github.com/SoWieMarkus/schmubble/new/internal/domain"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/new/internal/user"
)

const (
	statusPending  = "pending"
	statusAccepted = "accepted"
)

// Presence tells whether a user currently has a live connection.
type Presence interface {
	IsOnline(userID int64) bool
}

// Notifier pushes friend events to the affected user.
type Notifier interface {
	FriendRequestReceived(toUserID int64, from user.User)
	FriendRequestAccepted(toUserID int64, by user.User)
}

// Relation is one entry of a user's friend list.
type Relation struct {
	Other       user.User
	Status      string
	RequestedBy int64
	CreatedAt   time.Time
	RespondedAt *time.Time
}

// Overview groups the relations of a user.
type Overview struct {
	Friends  []Friend
	Incoming []Relation
	Outgoing []Relation
}

// Friend is an accepted friendship with the friend's online status.
type Friend struct {
	Relation
	Online bool
}

type Service struct {
	repo     Repository
	metrics  *metrics.Metrics
	presence Presence
	notifier Notifier
	now      func() time.Time
}

func NewService(repo Repository, m *metrics.Metrics) *Service {
	return &Service{
		repo:     repo,
		metrics:  m,
		presence: offline{},
		notifier: silent{},
		now:      func() time.Time { return time.Now().UTC() },
	}
}

// SetRealtime connects the service to live presence and push notifications.
// Without it everybody is offline and nothing is pushed.
func (s *Service) SetRealtime(p Presence, n Notifier) {
	s.presence, s.notifier = p, n
}

// Overview lists friends and open requests of a user.
func (s *Service) Overview(ctx context.Context, userID int64) (Overview, error) {
	relations, err := s.repo.List(ctx, userID)
	if err != nil {
		return Overview{}, err
	}
	o := Overview{Friends: []Friend{}, Incoming: []Relation{}, Outgoing: []Relation{}}
	for _, rel := range relations {
		switch {
		case rel.Status == statusAccepted:
			o.Friends = append(o.Friends, Friend{Relation: rel, Online: s.presence.IsOnline(rel.Other.ID)})
		case rel.RequestedBy == userID:
			o.Outgoing = append(o.Outgoing, rel)
		default:
			o.Incoming = append(o.Incoming, rel)
		}
	}
	return o, nil
}

// SendRequest asks username to become a friend. If they already asked the
// sender, the request is accepted right away. The returned relation is
// either "outgoing" or "friends".
func (s *Service) SendRequest(ctx context.Context, from user.User, username string) (user.Relation, error) {
	to, err := s.repo.UserByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		return "", err
	}
	if to.ID == from.ID {
		return "", domain.ErrFriendSelf
	}
	existing, found, err := s.repo.Get(ctx, from.ID, to.ID)
	if err != nil {
		return "", err
	}
	if found {
		switch {
		case existing.Status == statusAccepted:
			return "", domain.ErrAlreadyFriends
		case existing.RequestedBy == from.ID:
			return "", domain.ErrFriendRequestExists
		default:
			if err := s.Accept(ctx, from, to.ID); err != nil {
				return "", err
			}
			return user.RelationFriends, nil
		}
	}
	if err := s.repo.CreateRequest(ctx, from.ID, to.ID, s.now()); err != nil {
		return "", err
	}
	s.metrics.FriendRequest("sent")
	s.notifier.FriendRequestReceived(to.ID, from)
	return user.RelationOutgoing, nil
}

// Accept accepts the pending request otherID sent to me.
func (s *Service) Accept(ctx context.Context, me user.User, otherID int64) error {
	if err := s.repo.Accept(ctx, me.ID, otherID, s.now()); err != nil {
		return err
	}
	s.metrics.FriendRequest("accepted")
	s.notifier.FriendRequestAccepted(otherID, me)
	return nil
}

// Remove deletes any relation with otherID: it declines their request,
// cancels mine or ends the friendship.
func (s *Service) Remove(ctx context.Context, me, otherID int64) error {
	if err := s.repo.Delete(ctx, me, otherID); err != nil {
		return err
	}
	s.metrics.FriendRequest("removed")
	return nil
}

// AreFriends reports whether two users have an accepted friendship.
func (s *Service) AreFriends(ctx context.Context, a, b int64) (bool, error) {
	rel, found, err := s.repo.Get(ctx, a, b)
	if err != nil {
		return false, err
	}
	return found && rel.Status == statusAccepted, nil
}

// FriendIDs lists the ids of all accepted friends of a user.
func (s *Service) FriendIDs(ctx context.Context, userID int64) ([]int64, error) {
	return s.repo.FriendIDs(ctx, userID)
}

type offline struct{}

func (offline) IsOnline(int64) bool { return false }

type silent struct{}

func (silent) FriendRequestReceived(int64, user.User) {}
func (silent) FriendRequestAccepted(int64, user.User) {}
