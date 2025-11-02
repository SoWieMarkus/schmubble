package websocket

import (
	"encoding/json"
	"log/slog"
	"sync"

	"github.com/gorilla/websocket"

	"github.com/SoWieMarkus/schmubble/server/internal/shared/events"
	websocketEvents "github.com/SoWieMarkus/schmubble/server/internal/websocket/events"
)

type ConnectionManager struct {
	// Maps userID to websocket connections
	userConnections map[int64]*PlayerConnection

	connect    chan *PlayerConnection
	disconnect chan *PlayerConnection
	broadcast  chan []byte

	events events.Events

	mutex sync.RWMutex
}

type PlayerConnection struct {
	manager *ConnectionManager
	socket  *websocket.Conn
	send    chan []byte
	userID  int64
}

func NewConnectionManager(events events.Events) *ConnectionManager {
	return &ConnectionManager{
		userConnections: make(map[int64]*PlayerConnection),
		connect:         make(chan *PlayerConnection),
		disconnect:      make(chan *PlayerConnection),
		broadcast:       make(chan []byte),
		events:          events,
	}
}

func (manager *ConnectionManager) Start() {
	for {
		select {
		case connection := <-manager.connect:
			manager.handleConnection(connection)

		case connection := <-manager.disconnect:
			manager.handleDisconnection(connection)

		case message := <-manager.broadcast:
			manager.handleBroadcast(message)
		}
	}
}

func (m *ConnectionManager) handleConnection(conn *PlayerConnection) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.userConnections[conn.userID] = conn

	m.events.Publish(websocketEvents.ClientConnected{
		UserID: conn.userID,
	})

	slog.Info("player connected", "user_id", conn.userID)
}

func (m *ConnectionManager) handleDisconnection(conn *PlayerConnection) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Entferne aus User-Verbindungen
	if _, exists := m.userConnections[conn.userID]; exists {
		delete(m.userConnections, conn.userID)
		close(conn.send)
	}

	m.events.Publish(websocketEvents.ClientDisconnected{
		UserID: conn.userID,
	})

	slog.Info("player disconnected", "user_id", conn.userID)
}

func (manager *ConnectionManager) handleBroadcast(message []byte) {
	manager.mutex.RLock()
	defer manager.mutex.RUnlock()

	for _, conn := range manager.userConnections {
		select {
		case conn.send <- message:
		default:
			close(conn.send)
			delete(manager.userConnections, conn.userID)
		}
	}
}

// Send a message to a specific user
func (manager *ConnectionManager) NotifyUser(userID int64, message interface{}) {
	manager.mutex.RLock()
	conn, exists := manager.userConnections[userID]
	manager.mutex.RUnlock()

	if exists {
		conn.sendMessage(message)
	}
}

func (conn *PlayerConnection) sendMessage(message interface{}) {
	data, err := json.Marshal(message)
	if err != nil {
		slog.Error("failed to marshal websocket message", "error", err)
		return
	}

	select {
	case conn.send <- data:
	default:
		close(conn.send)
	}
}
