package websocket

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/SoWieMarkus/schmubble/server/internal/authentication"
	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
)

const (
	writeTimeout = 10 * time.Second
	readTimeout  = 60 * time.Second
	pingInterval = 54 * time.Second
	maxMsgSize   = 512
)

var socketUpgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// Allow all connections by default
		return true
	},
}

type WebSocketHandler struct {
	manager   *ConnectionManager
	generator authentication.TokenGenerator
}

func NewWebSocketHandler(manager *ConnectionManager, generator authentication.TokenGenerator) *WebSocketHandler {
	return &WebSocketHandler{
		manager:   manager,
		generator: generator,
	}
}

func (h *WebSocketHandler) HandleConnection(c echo.Context) error {
	// Upgrade the HTTP connection to a WebSocket connection
	socket, err := socketUpgrader.Upgrade(c.Response(), c.Request(), nil)
	if err != nil {
		slog.Error("websocket upgrade failed", "error", err)
		return err
	}

	// Get authorization token from query parameters
	authToken := c.Request().URL.Query().Get("token")

	userID, err := h.generator.Validate(authToken)
	if err != nil {
		slog.Error("invalid auth token", "error", err)
		if err := socket.Close(); err != nil {
			slog.Error("failed to close websocket connection", "error", err)
		}
		return echo.NewHTTPError(http.StatusUnauthorized, "invalid auth token")
	}

	// Create a new connection
	connection := &PlayerConnection{
		manager: h.manager,
		socket:  socket,
		send:    make(chan []byte, 256),
		userID:  userID,
	}

	// Register the new connection in the connection manager
	h.manager.connect <- connection

	// Start goroutines for reading and writing
	go connection.handleWriting()
	go connection.handleReading()

	return nil
}

func (conn *PlayerConnection) handleReading() {
	defer func() {
		conn.manager.disconnect <- conn
		if err := conn.socket.Close(); err != nil {
			slog.Error("failed to close websocket connection", "error", err)
		}
	}()

	conn.socket.SetReadLimit(maxMsgSize)
	if err := conn.socket.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
		slog.Error("failed to set read deadline", "error", err)
	}
	conn.socket.SetPongHandler(func(string) error {
		if err := conn.socket.SetReadDeadline(time.Now().Add(readTimeout)); err != nil {
			slog.Error("failed to set read deadline", "error", err)
		}
		return nil
	})

	for {
		_, _, err := conn.socket.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				slog.Error("websocket read error", "error", err)
			}
			break
		}
	}
}

func (conn *PlayerConnection) handleWriting() {
	ticker := time.NewTicker(pingInterval)
	defer func() {
		ticker.Stop()
		if err := conn.socket.Close(); err != nil {
			slog.Error("failed to close websocket connection", "error", err)
		}
	}()

	for {
		select {
		case message, ok := <-conn.send:
			if err := conn.socket.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
				slog.Error("failed to set write deadline", "error", err)
				return
			}
			if !ok {
				if err := conn.socket.WriteMessage(websocket.CloseMessage, []byte{}); err != nil {
					slog.Error("failed to write websocket close message", "error", err)
				}
				return
			}

			if err := conn.socket.WriteMessage(websocket.TextMessage, message); err != nil {
				slog.Error("websocket write error", "error", err)
				return
			}

		case <-ticker.C:
			if err := conn.socket.SetWriteDeadline(time.Now().Add(writeTimeout)); err != nil {
				slog.Error("failed to set write deadline", "error", err)
				return
			}
			if err := conn.socket.WriteMessage(websocket.PingMessage, nil); err != nil {
				slog.Error("failed to write websocket ping message", "error", err)
			}
		}
	}
}
