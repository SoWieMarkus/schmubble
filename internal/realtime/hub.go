// Package realtime pushes live events to the website over websockets:
// friends coming online or going offline, friend requests and changes in
// games. Every logged in tab holds one connection. Events only tell the
// client what changed; it refetches the data it needs over HTTP.
package realtime

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/game"
	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/user"
)

// Event types.
const (
	TypePresence       = "presence"
	TypeFriendRequest  = "friend.request"
	TypeFriendAccepted = "friend.accepted"
	// TypeEmote is a reaction in a game. It is no game event on purpose:
	// nothing changed, clients must not refetch the game.
	TypeEmote = "emote"
	// Game events are "game." followed by the kind of game.Event, for
	// example game.move or game.started.
	typeGamePrefix = "game."
)

// sendBuffer is the number of events a slow client may fall behind before
// its connection is closed. It reconnects and refetches everything.
const sendBuffer = 32

// Event is the JSON message sent to clients.
type Event struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type PresenceData struct {
	UserID int64 `json:"userId"`
	Online bool  `json:"online"`
}

type FriendData struct {
	User user.SummaryResponse `json:"user"`
}

type GameData struct {
	GameID  int64 `json:"gameId"`
	Version int64 `json:"version"`
	// Player who caused the change, 0 when nobody did.
	ActorPlayerID int64 `json:"actorPlayerId"`
}

type EmoteData struct {
	GameID int64 `json:"gameId"`
	// Player who sent the emote.
	PlayerID int64  `json:"playerId"`
	Emote    string `json:"emote"`
}

// Friends lists the friends of a user, to tell them about presence.
type Friends interface {
	FriendIDs(ctx context.Context, userID int64) ([]int64, error)
}

// CoPlayers lists the users sharing a running game with a user, to tell them
// about presence even when they are not friends.
type CoPlayers interface {
	CoPlayerIDs(ctx context.Context, userID int64) ([]int64, error)
}

// LastSeen records when a user was last connected.
type LastSeen interface {
	TouchLastSeen(ctx context.Context, userID int64) error
}

type client struct {
	userID int64
	send   chan []byte
	// close ends the connection, used for slow clients and shutdown.
	close context.CancelFunc
}

// Hub tracks open connections per user and fans events out to them.
type Hub struct {
	friends   Friends
	coPlayers CoPlayers
	lastSeen  LastSeen
	metrics   *metrics.Metrics

	mu      sync.Mutex
	clients map[int64]map[*client]struct{}
}

func NewHub(friends Friends, coPlayers CoPlayers, lastSeen LastSeen, m *metrics.Metrics) *Hub {
	return &Hub{
		friends:   friends,
		coPlayers: coPlayers,
		lastSeen:  lastSeen,
		metrics:   m,
		clients:   map[int64]map[*client]struct{}{},
	}
}

// IsOnline reports whether a user has at least one open connection.
func (h *Hub) IsOnline(userID int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return len(h.clients[userID]) > 0
}

// register adds a connection. The first connection of a user makes them
// online for their friends and co-players.
func (h *Hub) register(c *client) {
	h.mu.Lock()
	conns := h.clients[c.userID]
	if conns == nil {
		conns = map[*client]struct{}{}
		h.clients[c.userID] = conns
	}
	conns[c] = struct{}{}
	first := len(conns) == 1
	h.mu.Unlock()

	h.metrics.WebsocketConnected(1)
	if first {
		h.presenceChanged(c.userID, true)
	}
}

// unregister removes a connection. Without connections left the user goes
// offline for their friends and co-players.
func (h *Hub) unregister(c *client) {
	h.mu.Lock()
	conns := h.clients[c.userID]
	_, known := conns[c]
	delete(conns, c)
	last := known && len(conns) == 0
	if last {
		delete(h.clients, c.userID)
	}
	h.mu.Unlock()

	if !known {
		return
	}
	h.metrics.WebsocketConnected(-1)
	if last {
		h.presenceChanged(c.userID, false)
	}
}

func (h *Hub) presenceChanged(userID int64, online bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := h.lastSeen.TouchLastSeen(ctx, userID); err != nil {
		slog.Warn("touch last seen", "user_id", userID, "error", err)
	}
	friends, err := h.friends.FriendIDs(ctx, userID)
	if err != nil {
		slog.Warn("list friends for presence", "user_id", userID, "error", err)
	}
	coPlayers, err := h.coPlayers.CoPlayerIDs(ctx, userID)
	if err != nil {
		slog.Warn("list co-players for presence", "user_id", userID, "error", err)
	}
	h.Send(union(friends, coPlayers), Event{Type: TypePresence, Data: PresenceData{UserID: userID, Online: online}})
}

// union merges id lists without duplicates.
func union(a, b []int64) []int64 {
	seen := make(map[int64]struct{}, len(a)+len(b))
	out := make([]int64, 0, len(a)+len(b))
	for _, ids := range [][]int64{a, b} {
		for _, id := range ids {
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				out = append(out, id)
			}
		}
	}
	return out
}

// Send pushes an event to every connection of the given users.
func (h *Hub) Send(userIDs []int64, e Event) {
	if len(userIDs) == 0 {
		return
	}
	msg, err := json.Marshal(e)
	if err != nil {
		slog.Error("encode event", "type", e.Type, "error", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, id := range userIDs {
		for c := range h.clients[id] {
			select {
			case c.send <- msg:
				h.metrics.WebsocketEvent(e.Type, "sent")
			default:
				h.metrics.WebsocketEvent(e.Type, "dropped")
				c.close()
			}
		}
	}
}

// CloseAll ends every connection, used on shutdown.
func (h *Hub) CloseAll() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, conns := range h.clients {
		for c := range conns {
			c.close()
		}
	}
}

// FriendRequestReceived implements friend.Notifier.
func (h *Hub) FriendRequestReceived(toUserID int64, from user.User) {
	h.Send([]int64{toUserID}, Event{Type: TypeFriendRequest, Data: FriendData{User: user.ToSummary(from)}})
}

// FriendRequestAccepted implements friend.Notifier.
func (h *Hub) FriendRequestAccepted(toUserID int64, by user.User) {
	h.Send([]int64{toUserID}, Event{Type: TypeFriendAccepted, Data: FriendData{User: user.ToSummary(by)}})
}

// GameEvent implements game.Notifier.
func (h *Hub) GameEvent(userIDs []int64, e game.Event) {
	h.Send(userIDs, Event{Type: typeGamePrefix + e.Kind, Data: GameData{GameID: e.GameID, Version: e.Version, ActorPlayerID: e.ActorPlayerID}})
}

// GameEmote implements game.Emoter.
func (h *Hub) GameEmote(userIDs []int64, gameID, playerID int64, emote string) {
	h.Send(userIDs, Event{Type: TypeEmote, Data: EmoteData{GameID: gameID, PlayerID: playerID, Emote: emote}})
}
