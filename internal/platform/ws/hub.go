package ws

import (
	"context"
	"log/slog"
	"sync"

	"github.com/coder/websocket"
)

// Hub is an in-memory registry of active WebSocket connections keyed by user
// id. It is the notification fan-out layer: domain services publish events and
// the hub delivers them to every connection belonging to the target users.
//
// The hub holds no game state and is not the source of truth. If a client is
// offline it simply misses the push and refetches via REST on reconnect. This
// makes the whole realtime layer safely replaceable (e.g. Redis pub/sub) later.
type Hub struct {
	logger *slog.Logger
	mu     sync.RWMutex
	conns  map[int64]map[*Conn]struct{}

	// onConnect / onDisconnect are optional lifecycle hooks used to observe the
	// number of live connections (e.g. a Prometheus gauge). They must be
	// non-blocking; the hub calls them while serving a connection.
	onConnect    func()
	onDisconnect func()
}

func NewHub(logger *slog.Logger) *Hub {
	return &Hub{logger: logger, conns: make(map[int64]map[*Conn]struct{})}
}

// SetConnHooks registers optional callbacks invoked when a connection is
// registered and unregistered. Passing nil for either disables that hook.
func (h *Hub) SetConnHooks(onConnect, onDisconnect func()) {
	h.onConnect = onConnect
	h.onDisconnect = onDisconnect
}

// Serve wraps an accepted websocket connection, registers it for the given user
// and runs its read/write pumps until the connection closes or ctx is done. It
// blocks for the lifetime of the connection and cleans up on return.
func (h *Hub) Serve(ctx context.Context, userID int64, wsConn *websocket.Conn) {
	c := newConn(userID, wsConn, h.logger)
	h.register(c)
	defer h.unregister(c)

	go c.writePump(ctx)
	c.readPump(ctx) // blocks until the peer disconnects
	c.close()
}

// register adds a connection under its user id.
func (h *Hub) register(c *Conn) {
	h.mu.Lock()
	set, ok := h.conns[c.userID]
	if !ok {
		set = make(map[*Conn]struct{})
		h.conns[c.userID] = set
	}
	set[c] = struct{}{}
	h.mu.Unlock()
	if h.onConnect != nil {
		h.onConnect()
	}
}

// unregister removes a connection; the user bucket is dropped when empty.
func (h *Hub) unregister(c *Conn) {
	h.mu.Lock()
	set, ok := h.conns[c.userID]
	if !ok {
		h.mu.Unlock()
		return
	}
	delete(set, c)
	if len(set) == 0 {
		delete(h.conns, c.userID)
	}
	h.mu.Unlock()
	if h.onDisconnect != nil {
		h.onDisconnect()
	}
}

// Publish delivers a pre-serialized payload to every connection of each
// recipient user. Delivery is best-effort and non-blocking: if a connection's
// send buffer is full the message is dropped for that connection (the client
// will refetch state via REST). Publish never blocks the caller.
func (h *Hub) Publish(recipients []int64, payload []byte) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, uid := range recipients {
		for c := range h.conns[uid] {
			c.trySend(payload)
		}
	}
}

// ConnectionCount reports the number of currently registered connections. It is
// primarily useful for tests and diagnostics.
func (h *Hub) ConnectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	n := 0
	for _, set := range h.conns {
		n += len(set)
	}
	return n
}

// CloseAll gracefully closes every registered connection. It is invoked during
// server shutdown so no goroutines are leaked.
func (h *Hub) CloseAll() {
	h.mu.Lock()
	conns := make([]*Conn, 0)
	for _, set := range h.conns {
		for c := range set {
			conns = append(conns, c)
		}
	}
	h.mu.Unlock()
	for _, c := range conns {
		c.close()
	}
}
