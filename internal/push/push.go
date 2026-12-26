// Package push notifies players who do not have the app open: when it is
// their turn in a game, when they are invited to one, and when the daily challenge is still unplayed in the
// evening. Messages reach the Android app through Firebase Cloud Messaging
// and browsers through Web Push.
package push

import (
	"context"
	"errors"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/game"
)

// Kind is the way to a device.
type Kind string

const (
	KindFCM Kind = "fcm"
	KindWeb Kind = "web"
)

// Topics of messages. The app shows each in its own notification channel.
const (
	TopicTurn   = "turn"
	TopicInvite = "invite"
	TopicDaily  = "daily"
)

// Message is a notification, already in the language of the player.
type Message struct {
	Topic string `json:"topic"`
	Title string `json:"title"`
	Body  string `json:"body"`
	// A notification replaces an older one with the same tag.
	Tag string `json:"tag"`
	// Page of the website and the app to open, for example /games/12.
	Path string `json:"path"`
	// How long the message is worth delivering.
	TTL time.Duration `json:"-"`
	// Whether it should wake up a sleeping phone.
	Urgent bool `json:"-"`
}

// Target is a subscribed device.
type Target struct {
	// Firebase installation id or push URL.
	Endpoint string
	// Keys of a browser.
	P256dh, Auth string
}

// ErrGone tells that a device can not be reached anymore, because the app was
// uninstalled or the permission was taken away.
var ErrGone = errors.New("push subscription is gone")

// Sender delivers messages of one Kind. It returns ErrGone for devices to
// forget.
type Sender interface {
	Send(ctx context.Context, t Target, m Message) error
}

// Games hands out what players should be notified about, each turn and
// invitation once.
type Games interface {
	TakeWaitingTurns(ctx context.Context, minWait time.Duration) ([]game.WaitingTurn, error)
	TakeWaitingInvites(ctx context.Context, minWait time.Duration) ([]game.WaitingInvite, error)
}

// Daily tells about the challenge of today.
type Daily interface {
	// Reminder returns the running streak of a user, and whether there is a
	// challenge today that they have not played in any language.
	Reminder(ctx context.Context, userID int64) (streak int, open bool, err error)
}

// Presence tells whether a user has the app or the website open right now.
type Presence interface {
	IsOnline(userID int64) bool
}

// Metrics counts deliveries.
type Metrics interface {
	Push(kind, topic, outcome string)
}
