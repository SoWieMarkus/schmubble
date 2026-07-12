package ws

import (
	"log/slog"
	"net/http"

	"github.com/coder/websocket"

	"github.com/SoWieMarkus/schmubble/internal/platform/auth"
	appws "github.com/SoWieMarkus/schmubble/internal/platform/ws"
	"github.com/SoWieMarkus/schmubble/internal/transport/httpx"
)

// Handler upgrades HTTP requests to WebSocket connections and registers them
// with the hub. Authentication happens at upgrade time via a short-lived access
// token passed as a query parameter, since browsers cannot set custom headers
// on the WebSocket handshake.
type Handler struct {
	hub            *appws.Hub
	tokens         *auth.TokenManager
	logger         *slog.Logger
	allowedOrigins []string
}

func NewHandler(hub *appws.Hub, tokens *auth.TokenManager, logger *slog.Logger, allowedOrigins []string) *Handler {
	return &Handler{hub: hub, tokens: tokens, logger: logger, allowedOrigins: allowedOrigins}
}

// ServeHTTP handles GET /ws?token=<access>. On success it blocks for the
// lifetime of the connection, running the read and write pumps.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		httpx.Error(w, http.StatusUnauthorized, "missing token")
		return
	}
	claims, err := h.tokens.ParseAccessToken(token)
	if err != nil {
		httpx.Error(w, http.StatusUnauthorized, "invalid or expired token")
		return
	}

	c, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		OriginPatterns: h.allowedOrigins,
	})
	if err != nil {
		// Accept already wrote an error response.
		h.logger.Debug("websocket accept failed", "error", err)
		return
	}

	h.hub.Serve(r.Context(), claims.UserID, c)
}
