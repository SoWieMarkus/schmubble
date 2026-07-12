package ws

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	// sendBuffer bounds the per-connection outbound queue. When full, messages
	// are dropped (the client refetches via REST), so slow consumers can never
	// block the notifier or grow memory unbounded.
	sendBuffer = 32
	// pingInterval keeps idle connections and intermediaries alive and detects
	// dead peers.
	pingInterval = 30 * time.Second
	// writeTimeout bounds a single frame write.
	writeTimeout = 10 * time.Second
)

// Conn wraps a single authenticated WebSocket connection. Writes are serialized
// through a buffered channel drained by a dedicated write pump, so the hub can
// fan out to many connections concurrently without locking on I/O.
type Conn struct {
	userID int64
	ws     *websocket.Conn
	send   chan []byte
	logger *slog.Logger

	closeOnce sync.Once
	done      chan struct{}
}

func newConn(userID int64, wsConn *websocket.Conn, logger *slog.Logger) *Conn {
	return &Conn{
		userID: userID,
		ws:     wsConn,
		send:   make(chan []byte, sendBuffer),
		logger: logger,
		done:   make(chan struct{}),
	}
}

// trySend enqueues a payload without blocking. If the buffer is full the
// message is dropped for this connection.
func (c *Conn) trySend(payload []byte) {
	select {
	case c.send <- payload:
	default:
		// Slow consumer: drop and let the client resync via REST.
	}
}

// close initiates a graceful shutdown of the connection exactly once.
func (c *Conn) close() {
	c.closeOnce.Do(func() {
		close(c.done)
		_ = c.ws.Close(websocket.StatusNormalClosure, "")
	})
}

// writePump drains queued messages to the socket and sends periodic pings. It
// returns when the connection is closed or a write fails.
func (c *Conn) writePump(ctx context.Context) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-c.done:
			return
		case payload := <-c.send:
			if err := c.writeMessage(ctx, payload); err != nil {
				c.close()
				return
			}
		case <-ticker.C:
			pingCtx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := c.ws.Ping(pingCtx)
			cancel()
			if err != nil {
				c.close()
				return
			}
		}
	}
}

func (c *Conn) writeMessage(ctx context.Context, payload []byte) error {
	writeCtx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return c.ws.Write(writeCtx, websocket.MessageText, payload)
}

// readPump discards inbound frames (the protocol is server-push only) and
// exists to observe control frames and detect disconnects. It returns when the
// peer closes the connection or the context is cancelled.
func (c *Conn) readPump(ctx context.Context) {
	for {
		if _, _, err := c.ws.Read(ctx); err != nil {
			c.close()
			return
		}
	}
}
