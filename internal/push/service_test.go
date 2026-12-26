package push

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
	"github.com/SoWieMarkus/schmubble/pkg/match"
)

type sent struct {
	endpoint string
	message  Message
}

type fakeSender struct {
	mu   sync.Mutex
	sent []sent
	err  error
}

func (f *fakeSender) Send(_ context.Context, t Target, m Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, sent{t.Endpoint, m})
	return f.err
}

type fakeTurns []game.WaitingTurn

func (f fakeTurns) TakeWaitingTurns(context.Context, time.Duration) ([]game.WaitingTurn, error) {
	return f, nil
}

func (fakeTurns) TakeWaitingInvites(context.Context, time.Duration) ([]game.WaitingInvite, error) {
	return nil, nil
}

type fakeInvites []game.WaitingInvite

func (fakeInvites) TakeWaitingTurns(context.Context, time.Duration) ([]game.WaitingTurn, error) {
	return nil, nil
}

func (f fakeInvites) TakeWaitingInvites(context.Context, time.Duration) ([]game.WaitingInvite, error) {
	return f, nil
}

type fakeDaily struct {
	streak int
	open   bool
}

func (f *fakeDaily) Reminder(context.Context, int64) (int, bool, error) {
	return f.streak, f.open, nil
}

type online map[int64]bool

func (o online) IsOnline(id int64) bool { return o[id] }

type noMetrics struct{}

func (noMetrics) Push(string, string, string) {}

type fixture struct {
	t      *testing.T
	ctx    context.Context
	st     *store.Store
	svc    *Service
	fcm    *fakeSender
	daily  *fakeDaily
	online online
	now    time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	f := &fixture{t: t, ctx: context.Background(), st: storetest.New(t), fcm: &fakeSender{}, daily: &fakeDaily{open: true}, online: online{},
		now: time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)}
	f.svc = NewService(f.st, map[Kind]Sender{KindFCM: f.fcm, KindWeb: &fakeSender{}}, fakeTurns{}, f.daily, f.online, noMetrics{})
	f.svc.now = func() time.Time { return f.now }
	return f
}

// session creates a session of a user.
func (f *fixture) session(userID int64, token string) int64 {
	f.t.Helper()
	s, err := f.st.CreateSession(f.ctx, store.CreateSessionParams{
		TokenHash: []byte(token), UserID: userID, Now: f.now, ExpiresAt: f.now.AddDate(0, 0, 30),
	})
	if err != nil {
		f.t.Fatal(err)
	}
	return s.ID
}

// device creates a user with one subscribed app in Berlin.
func (f *fixture) device(name string) int64 {
	f.t.Helper()
	id := storetest.User(f.t, f.st, name).ID
	f.subscribe(id, f.session(id, name), name+"-phone")
	return id
}

func (f *fixture) subscribe(userID, sessionID int64, token string) {
	f.t.Helper()
	if err := f.svc.Subscribe(f.ctx, userID, sessionID, Subscription{Kind: KindFCM, Target: Target{Endpoint: token}, TimeZone: "Europe/Berlin"}); err != nil {
		f.t.Fatal(err)
	}
}

func (f *fixture) endpoints(userID int64) []string {
	f.t.Helper()
	rows, err := f.st.ListPushSubscriptionsOfUser(f.ctx, store.ListPushSubscriptionsOfUserParams{UserID: userID, Now: f.now})
	if err != nil {
		f.t.Fatal(err)
	}
	out := []string{}
	for _, r := range rows {
		out = append(out, r.Endpoint)
	}
	return out
}

func TestNotifyTurns(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	away, here, muted := f.device("away"), f.device("here"), f.device("muted")
	f.online[here] = true
	if err := f.svc.SaveSettings(f.ctx, muted, Settings{Daily: true, DailyMinute: 60, TimeZone: "Europe/Berlin"}); err != nil {
		t.Fatal(err)
	}
	last := &game.LastMove{Player: "Anna", Type: match.MoveTypePlace, Word: "QUIZ", Score: 48}
	f.svc.games = fakeTurns{{GameID: 7, UserID: away, Last: last}, {GameID: 8, UserID: here, Last: last}, {GameID: 9, UserID: muted, Last: last}}

	n, err := f.svc.NotifyTurns(f.ctx)
	if err != nil || n != 1 || len(f.fcm.sent) != 1 {
		t.Fatalf("expected one notification, got %d, %v, %+v", n, err, f.fcm.sent)
	}
	got := f.fcm.sent[0]
	if got.endpoint != "away-phone" || got.message.Body != "Anna played QUIZ (48 points)." || got.message.Path != "/games/7" || !got.message.Urgent {
		t.Fatalf("unexpected notification %+v", got)
	}
}

func TestNotifyInvites(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	away, here, muted := f.device("away"), f.device("here"), f.device("muted")
	f.online[here] = true
	if err := f.svc.SaveSettings(f.ctx, muted, Settings{Turns: true, Daily: true, TimeZone: "Europe/Berlin"}); err != nil {
		t.Fatal(err)
	}
	f.svc.games = fakeInvites{{GameID: 7, UserID: away, From: "Anna"}, {GameID: 7, UserID: here, From: "Anna"}, {GameID: 7, UserID: muted, From: "Anna"}}

	n, err := f.svc.NotifyInvites(f.ctx)
	if err != nil || n != 1 || len(f.fcm.sent) != 1 {
		t.Fatalf("expected one notification, got %d, %v, %+v", n, err, f.fcm.sent)
	}
	got := f.fcm.sent[0]
	if got.endpoint != "away-phone" || got.message.Topic != TopicInvite || got.message.Body != "Anna invites you to a game." || got.message.Path != "/games/7" {
		t.Fatalf("unexpected notification %+v", got)
	}
}

func TestGoneDeviceIsForgotten(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	id := f.device("anna")
	f.svc.games = fakeTurns{{GameID: 7, UserID: id}}

	f.fcm.err = errors.New("no network")
	if n, err := f.svc.NotifyTurns(f.ctx); err != nil || n != 0 {
		t.Fatalf("a failed delivery is no error of the job: %d, %v", n, err)
	}
	if got := f.endpoints(id); len(got) != 1 {
		t.Fatalf("a failure must not forget the device: %v", got)
	}
	f.fcm.err = ErrGone
	if _, err := f.svc.NotifyTurns(f.ctx); err != nil {
		t.Fatal(err)
	}
	if got := f.endpoints(id); len(got) != 0 {
		t.Fatalf("a gone device must be forgotten: %v", got)
	}
}

func TestSubscriptionFollowsSession(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	anna, bob := storetest.User(t, f.st, "anna").ID, storetest.User(t, f.st, "bob").ID
	first, second, bobs := f.session(anna, "a1"), f.session(anna, "a2"), f.session(bob, "b1")

	f.subscribe(anna, first, "old-token")
	f.subscribe(anna, first, "phone") // a new token replaces the old one
	f.subscribe(anna, second, "tablet")
	if got := f.endpoints(anna); !slices.Equal(got, []string{"phone", "tablet"}) {
		t.Fatalf("devices of anna: %v", got)
	}
	// Bob logs in on the phone of anna.
	f.subscribe(bob, bobs, "phone")
	if got := f.endpoints(anna); !slices.Equal(got, []string{"tablet"}) {
		t.Fatalf("the phone moved to bob, anna still has %v", got)
	}
	// Logging out ends the notifications.
	if _, err := f.st.DeleteSession(f.ctx, store.DeleteSessionParams{ID: bobs, UserID: bob}); err != nil {
		t.Fatal(err)
	}
	if got := f.endpoints(bob); len(got) != 0 {
		t.Fatalf("bob logged out but has %v", got)
	}
	// So does a session that ended by itself.
	f.now = f.now.AddDate(0, 0, 31)
	if got := f.endpoints(anna); len(got) != 0 {
		t.Fatalf("the sessions of anna expired but she has %v", got)
	}
}

func TestRemindDaily(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.daily.streak = 12
	anna := f.device("anna")
	remind := func(at string) int {
		t.Helper()
		f.now, _ = time.Parse(time.RFC3339, at)
		n, err := f.svc.RemindDaily(f.ctx)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	// 19:00 in Berlin is 18:00 UTC in winter.
	if n := remind("2026-12-10T17:59:00Z"); n != 0 {
		t.Fatal("reminded too early")
	}
	f.online[anna] = true
	if n := remind("2026-12-10T18:00:00Z"); n != 0 {
		t.Fatal("reminded while online")
	}
	f.online[anna] = false
	if n := remind("2026-12-10T18:20:00Z"); n != 1 {
		t.Fatal("not reminded after leaving")
	}
	if m := f.fcm.sent[0].message; m.Topic != TopicDaily || m.Body != "Play today to keep your streak of 12 days alive." || m.TTL != 5*time.Hour+40*time.Minute {
		t.Fatalf("unexpected reminder %+v", m)
	}
	if n := remind("2026-12-10T18:21:00Z"); n != 0 {
		t.Fatal("reminded twice")
	}
	if n := remind("2026-12-11T19:00:00Z"); n != 0 {
		t.Fatal("reminded an hour late")
	}
	f.daily.open = false
	if n := remind("2026-12-12T18:00:00Z"); n != 0 {
		t.Fatal("reminded although it was played")
	}
}

func TestReminderAt(t *testing.T) {
	t.Parallel()
	day := func(s string) time.Time { d, _ := time.Parse(time.DateOnly, s); return d }
	tests := []struct {
		name, day, zone string
		minute          int
		want            string
	}{
		{"winter", "2026-12-10", "Europe/Berlin", 19 * 60, "2026-12-10T18:00:00Z"},
		{"summer", "2026-07-10", "Europe/Berlin", 19 * 60, "2026-07-10T17:00:00Z"},
		// The challenge of the 10th runs until 1:00 on the 11th in Berlin.
		{"after local midnight", "2026-12-10", "Europe/Berlin", 30, "2026-12-10T23:30:00Z"},
		{"west", "2026-12-10", "America/Los_Angeles", 19 * 60, "2026-12-10T03:00:00Z"},
		{"east", "2026-12-10", "Pacific/Auckland", 9 * 60, "2026-12-10T20:00:00Z"},
		{"unknown zone", "2026-12-10", "Nowhere/City", 19 * 60, "2026-12-10T19:00:00Z"},
	}
	for _, tt := range tests {
		at, ok := reminderAt(day(tt.day), Settings{DailyMinute: tt.minute, TimeZone: tt.zone})
		if got := at.UTC().Format(time.RFC3339); !ok || got != tt.want {
			t.Errorf("%s: got %s %v, want %s", tt.name, got, ok, tt.want)
		}
	}
}

func TestSubscribeValidation(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	anna := storetest.User(t, f.st, "anna").ID
	session := f.session(anna, "a")
	key, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	p256dh := base64.RawURLEncoding.EncodeToString(key.PublicKey().Bytes())
	auth := base64.RawURLEncoding.EncodeToString(make([]byte, 16))
	web := func(endpoint, p256dh, auth string) Subscription {
		return Subscription{Kind: KindWeb, Target: Target{Endpoint: endpoint, P256dh: p256dh, Auth: auth}, TimeZone: "UTC"}
	}
	tests := []struct {
		name string
		sub  Subscription
		want error
	}{
		{"valid", web("https://push.example/x", p256dh, auth), nil},
		{"plain http", web("http://push.example/x", p256dh, auth), ErrInvalidSubscription},
		{"other port", web("https://push.example:8443/x", p256dh, auth), ErrInvalidSubscription},
		{"bad key", web("https://push.example/x", "AAAA", auth), ErrInvalidSubscription},
		{"bad auth", web("https://push.example/x", p256dh, "AAAA"), ErrInvalidSubscription},
		{"time zone", Subscription{Kind: KindFCM, Target: Target{Endpoint: "t"}, TimeZone: "Local"}, ErrInvalidTimeZone},
	}
	for _, tt := range tests {
		if err := f.svc.Subscribe(f.ctx, anna, session, tt.sub); !errors.Is(err, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.name, err, tt.want)
		}
	}
	delete(f.svc.senders, KindFCM)
	err = f.svc.Subscribe(f.ctx, anna, session, Subscription{Kind: KindFCM, Target: Target{Endpoint: "t"}, TimeZone: "UTC"})
	if !errors.Is(err, ErrNotSupported) {
		t.Errorf("without firebase: got %v", err)
	}
}
