package push

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"time"
	_ "time/tzdata" // the zones of players, whatever the host has installed

	"golang.org/x/sync/errgroup"

	"github.com/SoWieMarkus/schmubble/internal/platform/store"
	pkgdaily "github.com/SoWieMarkus/schmubble/pkg/daily"
)

const (
	// gameWait is how long a turn or an invitation waits before its player is
	// notified. It
	// covers switching between apps and connections that died unnoticed,
	// which count as online until the next ping (see package realtime).
	gameWait = time.Minute
	// gameTTL is how long a notification about a game is worth delivering.
	gameTTL = 24 * time.Hour
	// reminderWindow is how late a daily reminder may come, for example
	// because the player was online or the server was down.
	reminderWindow = time.Hour

	sendTimeout = 10 * time.Second
	// parallelUsers is the number of users notified at the same time.
	parallelUsers = 8

	defaultDailyMinute = 19 * 60
	defaultTimeZone    = "UTC"
)

// Settings are what a user wants to be notified about.
type Settings struct {
	Turns   bool
	Invites bool
	Daily   bool
	// Local time of the daily reminder in minutes after midnight.
	DailyMinute int
	TimeZone    string
}

// Status is what a device needs to know to subscribe.
type Status struct {
	Settings Settings
	// Whether the device of the session gets notifications.
	Subscribed bool
	// Kinds of devices the server can reach.
	FCM bool
	Web bool
}

// Subscription is a device that wants notifications.
type Subscription struct {
	Kind     Kind
	Target   Target
	TimeZone string
}

type Service struct {
	st       *store.Store
	senders  map[Kind]Sender
	games    Games
	daily    Daily
	presence Presence
	metrics  Metrics
	now      func() time.Time
}

// NewService creates the service. Kinds without a sender are turned off.
func NewService(st *store.Store, senders map[Kind]Sender, games Games, daily Daily, presence Presence, m Metrics) *Service {
	return &Service{st: st, senders: senders, games: games, daily: daily, presence: presence, metrics: m,
		now: func() time.Time { return time.Now().UTC() }}
}

// Status returns the settings of a user and whether the session subscribed.
func (s *Service) Status(ctx context.Context, userID, sessionID int64) (Status, error) {
	settings, err := s.settings(ctx, userID)
	if err != nil {
		return Status{}, err
	}
	n, err := s.st.CountPushSubscriptionsOfSession(ctx, sessionID)
	if err != nil {
		return Status{}, fmt.Errorf("count push subscriptions: %w", err)
	}
	return Status{Settings: settings, Subscribed: n > 0, FCM: s.senders[KindFCM] != nil, Web: s.senders[KindWeb] != nil}, nil
}

func (s *Service) settings(ctx context.Context, userID int64) (Settings, error) {
	row, err := s.st.GetPushSettings(ctx, userID)
	if store.IsNotFound(err) {
		return Settings{Turns: true, Invites: true, Daily: true, DailyMinute: defaultDailyMinute, TimeZone: defaultTimeZone}, nil
	}
	if err != nil {
		return Settings{}, fmt.Errorf("get push settings: %w", err)
	}
	return fromStore(row), nil
}

func fromStore(row store.PushSetting) Settings {
	return Settings{Turns: row.Turns == 1, Invites: row.Invites == 1, Daily: row.Daily == 1, DailyMinute: int(row.DailyMinute), TimeZone: row.TimeZone}
}

// SaveSettings changes what a user is notified about.
func (s *Service) SaveSettings(ctx context.Context, userID int64, in Settings) error {
	if err := checkTimeZone(in.TimeZone); err != nil {
		return err
	}
	if in.DailyMinute < 0 || in.DailyMinute >= 24*60 {
		return ErrInvalidTime
	}
	if err := s.st.SavePushSettings(ctx, store.SavePushSettingsParams{
		UserID: userID, Turns: boolInt(in.Turns), Invites: boolInt(in.Invites), Daily: boolInt(in.Daily),
		DailyMinute: int64(in.DailyMinute), TimeZone: in.TimeZone,
	}); err != nil {
		return fmt.Errorf("save push settings: %w", err)
	}
	return nil
}

// Subscribe sends the notifications of a user to the device of a session,
// in place of the one it had before.
func (s *Service) Subscribe(ctx context.Context, userID, sessionID int64, sub Subscription) error {
	if s.senders[sub.Kind] == nil {
		return ErrNotSupported
	}
	if err := checkTimeZone(sub.TimeZone); err != nil {
		return err
	}
	if sub.Kind == KindWeb {
		if err := checkWebTarget(sub.Target); err != nil {
			return err
		}
	}
	return s.st.InTx(ctx, func(q *store.Queries) error {
		if err := q.DeletePushSubscriptionOfSession(ctx, sessionID); err != nil {
			return fmt.Errorf("delete push subscription: %w", err)
		}
		if err := q.CreatePushSubscription(ctx, store.CreatePushSubscriptionParams{
			UserID: userID, SessionID: sessionID, Kind: string(sub.Kind), Endpoint: sub.Target.Endpoint,
			P256dh: sub.Target.P256dh, Auth: sub.Target.Auth, Now: s.now(),
		}); err != nil {
			return fmt.Errorf("create push subscription: %w", err)
		}
		if err := q.SavePushTimeZone(ctx, store.SavePushTimeZoneParams{UserID: userID, TimeZone: sub.TimeZone}); err != nil {
			return fmt.Errorf("save time zone: %w", err)
		}
		return nil
	})
}

// Unsubscribe ends the notifications of the device of a session.
func (s *Service) Unsubscribe(ctx context.Context, sessionID int64) error {
	if err := s.st.DeletePushSubscriptionOfSession(ctx, sessionID); err != nil {
		return fmt.Errorf("delete push subscription: %w", err)
	}
	return nil
}

// NotifyTurns tells players who are not online that it is their turn. It
// returns the number of players notified. A background job calls it.
func (s *Service) NotifyTurns(ctx context.Context) (int, error) {
	turns, err := s.games.TakeWaitingTurns(ctx, gameWait)
	// The turns that could be read are taken now, notify about them anyway.
	errs := []error{err}
	jobs := make([]job, 0, len(turns))
	for _, turn := range turns {
		settings, locale, ok, err := s.away(ctx, turn.UserID)
		if err != nil {
			errs = append(errs, err)
		}
		if ok && settings.Turns {
			title, body := turnText(locale, turn)
			jobs = append(jobs, job{userID: turn.UserID, message: gameMessage(TopicTurn, turn.GameID, title, body)})
		}
	}
	n, err := s.deliver(ctx, jobs)
	return n, errors.Join(append(errs, err)...)
}

// NotifyInvites tells players who are not online that a friend invited them
// to a game. It returns the number of invitations delivered. A background job
// calls it.
func (s *Service) NotifyInvites(ctx context.Context) (int, error) {
	invites, err := s.games.TakeWaitingInvites(ctx, gameWait)
	errs := []error{err}
	jobs := make([]job, 0, len(invites))
	for _, invite := range invites {
		settings, locale, ok, err := s.away(ctx, invite.UserID)
		if err != nil {
			errs = append(errs, err)
		}
		if ok && settings.Invites {
			title, body := inviteText(locale, invite)
			jobs = append(jobs, job{userID: invite.UserID, message: gameMessage(TopicInvite, invite.GameID, title, body)})
		}
	}
	n, err := s.deliver(ctx, jobs)
	return n, errors.Join(append(errs, err)...)
}

// away returns the settings and the language of a user. ok is false when they
// are online: they saw the news in the app.
func (s *Service) away(ctx context.Context, userID int64) (settings Settings, locale string, ok bool, err error) {
	if s.presence.IsOnline(userID) {
		return Settings{}, "", false, nil
	}
	settings, err = s.settings(ctx, userID)
	if err != nil {
		return Settings{}, "", false, err
	}
	user, err := s.st.GetUser(ctx, userID)
	if err != nil {
		return Settings{}, "", false, fmt.Errorf("get user: %w", err)
	}
	return settings, user.Locale, true, nil
}

// gameMessage is a notification about a game. The latest one of a game
// replaces those before.
func gameMessage(topic string, gameID int64, title, body string) Message {
	id := strconv.FormatInt(gameID, 10)
	return Message{Topic: topic, Title: title, Body: body, Tag: "game-" + id, Path: "/games/" + id, TTL: gameTTL, Urgent: true}
}

// RemindDaily reminds players of the daily challenge they have not played
// yet, at the time of day they chose. It returns the number of players
// reminded. A background job calls it.
func (s *Service) RemindDaily(ctx context.Context) (int, error) {
	now := s.now()
	today := pkgdaily.Today(now)
	date := pkgdaily.FormatDate(today)
	rows, err := s.st.ListDailyReminders(ctx, date)
	if err != nil {
		return 0, fmt.Errorf("list daily reminders: %w", err)
	}
	var errs []error
	jobs := []job{}
	for _, row := range rows {
		userID, settings := row.PushSetting.UserID, fromStore(row.PushSetting)
		at, ok := reminderAt(today, settings)
		// Who is online is reminded once they leave, if it is not too late.
		if !ok || now.Before(at) || !now.Before(at.Add(reminderWindow)) || s.presence.IsOnline(userID) {
			continue
		}
		streak, open, err := s.daily.Reminder(ctx, userID)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		// Marked first: a missed reminder is better than one every minute.
		if err := s.st.MarkDailyReminded(ctx, store.MarkDailyRemindedParams{Today: date, UserID: userID}); err != nil {
			errs = append(errs, fmt.Errorf("mark daily reminder: %w", err))
			continue
		}
		if !open {
			continue
		}
		title, body := dailyText(row.Locale, streak)
		jobs = append(jobs, job{userID: userID, message: Message{
			Topic: TopicDaily, Title: title, Body: body, Tag: "daily", Path: "/daily", TTL: today.AddDate(0, 0, 1).Sub(now),
		}})
	}
	n, err := s.deliver(ctx, jobs)
	return n, errors.Join(append(errs, err)...)
}

// reminderAt returns when the local time of day of the reminder falls into
// the UTC day today. ok is false on the rare days it does not, when the
// clocks change.
func reminderAt(today time.Time, settings Settings) (at time.Time, ok bool) {
	loc, err := time.LoadLocation(settings.TimeZone)
	if err != nil {
		loc = time.UTC
	}
	end := today.AddDate(0, 0, 1)
	y, m, d := today.In(loc).Date()
	// The UTC day covers parts of two local days.
	for i := range 2 {
		at = time.Date(y, m, d+i, 0, settings.DailyMinute, 0, 0, loc)
		if !at.Before(today) && at.Before(end) {
			return at, true
		}
	}
	return time.Time{}, false
}

// job is a message to every device of a user.
type job struct {
	userID  int64
	message Message
}

// deliver sends the messages and returns how many users got one on at least
// one device. Failed deliveries are logged and not repeated.
func (s *Service) deliver(ctx context.Context, jobs []job) (int, error) {
	reached := make([]bool, len(jobs))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(parallelUsers)
	for i, j := range jobs {
		g.Go(func() error {
			rows, err := s.st.ListPushSubscriptionsOfUser(ctx, store.ListPushSubscriptionsOfUserParams{UserID: j.userID, Now: s.now()})
			if err != nil {
				return fmt.Errorf("list push subscriptions: %w", err)
			}
			for _, row := range rows {
				if s.send(ctx, row, j.message) {
					reached[i] = true
				}
			}
			return nil
		})
	}
	err := g.Wait()
	n := 0
	for _, r := range reached {
		if r {
			n++
		}
	}
	return n, err
}

func (s *Service) send(ctx context.Context, row store.PushSubscription, m Message) bool {
	sender := s.senders[Kind(row.Kind)]
	if sender == nil {
		return false
	}
	sendCtx, cancel := context.WithTimeout(ctx, sendTimeout)
	defer cancel()
	err := sender.Send(sendCtx, Target{Endpoint: row.Endpoint, P256dh: row.P256dh, Auth: row.Auth}, m)
	switch {
	case err == nil:
		s.metrics.Push(row.Kind, m.Topic, "sent")
		return true
	case errors.Is(err, ErrGone):
		s.metrics.Push(row.Kind, m.Topic, "gone")
		if err := s.st.DeletePushSubscription(ctx, store.DeletePushSubscriptionParams{ID: row.ID, Endpoint: row.Endpoint}); err != nil {
			slog.WarnContext(ctx, "delete gone push subscription", "user_id", row.UserID, "error", err)
		}
	default:
		s.metrics.Push(row.Kind, m.Topic, "failed")
		slog.WarnContext(ctx, "send push notification", "user_id", row.UserID, "kind", row.Kind, "error", err)
	}
	return false
}

func checkTimeZone(name string) error {
	// LoadLocation takes both of these for zones of the server.
	if name == "" || name == "Local" {
		return ErrInvalidTimeZone
	}
	if _, err := time.LoadLocation(name); err != nil {
		return ErrInvalidTimeZone
	}
	return nil
}

func boolInt(b bool) int64 {
	if b {
		return 1
	}
	return 0
}
