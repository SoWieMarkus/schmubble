package friend

import (
	"context"
	"errors"
	"testing"

	"github.com/SoWieMarkus/schmubble/new/internal/domain"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/store/storetest"
	"github.com/SoWieMarkus/schmubble/new/internal/user"
)

type recorder struct {
	received []int64
	accepted []int64
}

func (r *recorder) FriendRequestReceived(to int64, _ user.User) { r.received = append(r.received, to) }
func (r *recorder) FriendRequestAccepted(to int64, _ user.User) { r.accepted = append(r.accepted, to) }

type presence map[int64]bool

func (p presence) IsOnline(id int64) bool { return p[id] }

func setup(t *testing.T) (*Service, *recorder, *store.Store) {
	t.Helper()
	st := storetest.New(t)
	s := NewService(NewRepository(st), metrics.New("test", nil))
	rec := &recorder{}
	s.SetRealtime(presence{}, rec)
	return s, rec, st
}

func newUser(t *testing.T, st *store.Store, name string) user.User {
	t.Helper()
	return user.FromStore(storetest.User(t, st, name))
}

func TestRequestAcceptAndRemove(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, rec, st := setup(t)
	alice, bob := newUser(t, st, "alice"), newUser(t, st, "bob")
	s.SetRealtime(presence{bob.ID: true}, rec)

	relation, err := s.SendRequest(ctx, alice, "BOB")
	if err != nil || relation != user.RelationOutgoing {
		t.Fatalf("send request: %v %v", relation, err)
	}
	if len(rec.received) != 1 || rec.received[0] != bob.ID {
		t.Fatalf("bob must be notified, got %v", rec.received)
	}
	if _, err := s.SendRequest(ctx, alice, "bob"); !errors.Is(err, domain.ErrFriendRequestExists) {
		t.Fatalf("expected duplicate request error, got %v", err)
	}

	aliceView, err := s.Overview(ctx, alice.ID)
	if err != nil || len(aliceView.Outgoing) != 1 || len(aliceView.Incoming) != 0 || len(aliceView.Friends) != 0 {
		t.Fatalf("unexpected overview of alice: %+v %v", aliceView, err)
	}
	bobView, err := s.Overview(ctx, bob.ID)
	if err != nil || len(bobView.Incoming) != 1 || bobView.Incoming[0].Other.ID != alice.ID {
		t.Fatalf("unexpected overview of bob: %+v %v", bobView, err)
	}

	// Only the receiver can accept.
	if err := s.Accept(ctx, alice, bob.ID); !errors.Is(err, domain.ErrFriendRequestMissing) {
		t.Fatalf("sender must not accept own request, got %v", err)
	}
	if err := s.Accept(ctx, bob, alice.ID); err != nil {
		t.Fatal(err)
	}
	if len(rec.accepted) != 1 || rec.accepted[0] != alice.ID {
		t.Fatalf("alice must be notified, got %v", rec.accepted)
	}
	if _, err := s.SendRequest(ctx, bob, "alice"); !errors.Is(err, domain.ErrAlreadyFriends) {
		t.Fatalf("expected already friends, got %v", err)
	}

	aliceView, err = s.Overview(ctx, alice.ID)
	if err != nil || len(aliceView.Friends) != 1 || !aliceView.Friends[0].Online {
		t.Fatalf("bob must be an online friend of alice: %+v %v", aliceView, err)
	}
	if ok, err := s.AreFriends(ctx, bob.ID, alice.ID); err != nil || !ok {
		t.Fatalf("expected friends: %v %v", ok, err)
	}
	if ids, err := s.FriendIDs(ctx, alice.ID); err != nil || len(ids) != 1 || ids[0] != bob.ID {
		t.Fatalf("unexpected friend ids %v %v", ids, err)
	}

	if err := s.Remove(ctx, bob.ID, alice.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Remove(ctx, bob.ID, alice.ID); !errors.Is(err, domain.ErrFriendshipNotFound) {
		t.Fatalf("expected not found after removal, got %v", err)
	}
	if ok, _ := s.AreFriends(ctx, alice.ID, bob.ID); ok {
		t.Fatal("friendship must be gone")
	}
}

func TestCrossingRequestsBecomeFriends(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, rec, st := setup(t)
	alice, bob := newUser(t, st, "alice"), newUser(t, st, "bob")

	if _, err := s.SendRequest(ctx, alice, "bob"); err != nil {
		t.Fatal(err)
	}
	relation, err := s.SendRequest(ctx, bob, "alice")
	if err != nil || relation != user.RelationFriends {
		t.Fatalf("answering request must befriend: %v %v", relation, err)
	}
	if len(rec.accepted) != 1 || rec.accepted[0] != alice.ID {
		t.Fatalf("alice must be told about the acceptance, got %v", rec.accepted)
	}
}

func TestRequestErrors(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	s, _, st := setup(t)
	alice := newUser(t, st, "alice")

	if _, err := s.SendRequest(ctx, alice, "alice"); !errors.Is(err, domain.ErrFriendSelf) {
		t.Fatalf("expected self error, got %v", err)
	}
	if _, err := s.SendRequest(ctx, alice, "nobody"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("expected unknown user, got %v", err)
	}
	if err := s.Remove(ctx, alice.ID, 999); !errors.Is(err, domain.ErrFriendshipNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}
