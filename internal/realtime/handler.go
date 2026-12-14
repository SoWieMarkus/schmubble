package realtime

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/coder/websocket"

	"github.com/SoWieMarkus/schmubble/internal/auth"
)

const (
	pingInterval = 30 * time.Second
	writeTimeout = 10 * time.Second
)

// Handler upgrades requests to websockets.
type Handler struct {
	hub *Hub
	// originHost is host[:port] of the website, the only origin allowed.
	originHost string
}

func NewHandler(hub *Hub, originHost string) *Handler {
	return &Handler{hub: hub, originHost: originHost}
}

// ServeHTTP opens the event stream of the logged in user. It must run
// behind auth.RequireUser and outside of request timeouts.
//
//	@Summary		Live events
//	@Description	Websocket that pushes JSON messages {"type": ..., "data": ...}.
//	@Description	Types: presence {userId, online}, friend.request {user}, friend.accepted {user},
//	@Description	game.invited, game.updated, game.started, game.move, game.finished, game.abandoned {gameId, version, actorPlayerId}.
//	@Description	emote {gameId, playerId, emote} is a live reaction of another player, nothing to refetch.
//	@Description	presence goes to friends and to the players of shared waiting or running games.
//	@Tags			realtime
//	@Success		101
//	@Failure		401	{object}	httpx.Problem
//	@Router			/ws [get]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{h.originHost}})
	if err != nil {
		// Accept already wrote the error response.
		slog.DebugContext(r.Context(), "websocket upgrade failed", "error", err)
		return
	}
	defer conn.CloseNow() //nolint:errcheck

	// The request context ends with the handler, the connection lives on
	// its own context that ends when the client goes away or is closed.
	ctx, cancel := context.WithCancel(context.WithoutCancel(r.Context()))
	defer cancel()
	ctx = conn.CloseRead(ctx)

	c := &client{userID: auth.CurrentUser(r).UserID, send: make(chan []byte, sendBuffer), close: cancel}
	h.hub.register(c)
	defer h.hub.unregister(c)

	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			conn.Close(websocket.StatusGoingAway, "closing") //nolint:errcheck
			return
		case msg := <-c.send:
			if err := write(ctx, conn, msg); err != nil {
				return
			}
		case <-ping.C:
			pingCtx, cancelPing := context.WithTimeout(ctx, writeTimeout)
			err := conn.Ping(pingCtx)
			cancelPing()
			if err != nil {
				return
			}
		}
	}
}

func write(ctx context.Context, conn *websocket.Conn, msg []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	err := conn.Write(ctx, websocket.MessageText, msg)
	if err != nil && !errors.Is(err, context.Canceled) {
		slog.Debug("websocket write failed", "error", err)
	}
	return err
}
