package user

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/new/internal/domain"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/store/storetest"
)

func befriend(t *testing.T, st *store.Store, from, to int64, accepted bool) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UTC()
	if _, err := st.CreateFriendRequest(ctx, store.CreateFriendRequestParams{UserLow: min(from, to), UserHigh: max(from, to), RequestedBy: from, Now: now}); err != nil {
		t.Fatal(err)
	}
	if accepted {
		if _, err := st.AcceptFriendRequest(ctx, store.AcceptFriendRequestParams{UserLow: min(from, to), UserHigh: max(from, to), AcceptedBy: to, Now: &now}); err != nil {
			t.Fatal(err)
		}
	}
}

func TestProfileRelations(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	me := storetest.User(t, st, "myself")
	friend := storetest.User(t, st, "friend")
	asked := storetest.User(t, st, "asked")
	asker := storetest.User(t, st, "asker")
	storetest.User(t, st, "stranger")
	befriend(t, st, me.ID, friend.ID, true)
	befriend(t, st, me.ID, asked.ID, false)
	befriend(t, st, asker.ID, me.ID, false)

	cases := map[string]Relation{
		"myself":   RelationSelf,
		"FRIEND":   RelationFriends,
		"asked":    RelationOutgoing,
		"asker":    RelationIncoming,
		"stranger": RelationNone,
	}
	for username, want := range cases {
		p, err := s.Profile(ctx, me.ID, username)
		if err != nil {
			t.Fatalf("%s: %v", username, err)
		}
		if p.Relation != want {
			t.Errorf("%s: expected %s, got %s", username, want, p.Relation)
		}
	}
	if _, err := s.Profile(ctx, me.ID, "ghost"); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestSearch(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	me := storetest.User(t, st, "anna")
	storetest.User(t, st, "annabelle")
	storetest.User(t, st, "Annika")
	storetest.User(t, st, "bob")

	got, err := s.Search(ctx, me.ID, "ann")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Username != "annabelle" || got[1].Username != "Annika" {
		t.Fatalf("expected annabelle and Annika without myself, got %+v", got)
	}
	// LIKE wildcards are not interpreted.
	if got, err := s.Search(ctx, me.ID, "%"); err != nil || len(got) != 0 {
		t.Fatalf("wildcard search must find nothing, got %+v %v", got, err)
	}
}

func TestUpdateProfile(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	st := storetest.New(t)
	s := NewService(NewRepository(st))
	me := storetest.User(t, st, "markus")

	u, err := s.UpdateProfile(ctx, me.ID, ProfileChange{DisplayName: " Markus ", Avatar: "chester", Locale: "de"})
	if err != nil {
		t.Fatal(err)
	}
	if u.DisplayName != "Markus" || u.Avatar != "chester" || u.Locale != "de" {
		t.Fatalf("unexpected profile %+v", u)
	}
	if _, err := s.UpdateProfile(ctx, me.ID, ProfileChange{DisplayName: "x", Avatar: "../secret", Locale: "de"}); !errors.Is(err, domain.ErrUnknownAvatar) {
		t.Fatalf("expected unknown avatar, got %v", err)
	}
	if _, err := s.UpdateProfile(ctx, me.ID, ProfileChange{DisplayName: "  ", Avatar: "default", Locale: "de"}); err == nil {
		t.Fatal("expected error for empty display name")
	}
}
