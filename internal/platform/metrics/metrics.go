// Package metrics exposes the business metrics of schmubble like logins,
// games, moves, bots and websockets. HTTP, database pool and runtime metrics
// come from the embedded gokit registry.
package metrics

import (
	"database/sql"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	kitmetrics "github.com/SoWieMarkus/gokit/metrics"
)

const namespace = "schmubble"

type Metrics struct {
	*kitmetrics.Registry

	logins         *prometheus.CounterVec
	friendRequests *prometheus.CounterVec

	gamesCreated  prometheus.Counter
	gamesFinished *prometheus.CounterVec
	moves         *prometheus.CounterVec
	emotes        *prometheus.CounterVec
	botThinking   *prometheus.HistogramVec
	wsConnections prometheus.Gauge
	wsEvents      *prometheus.CounterVec
	pushMessages  *prometheus.CounterVec
}

// New registers all collectors on a fresh registry. db may be nil, which is
// handy in tests.
func New(version string, db *sql.DB) *Metrics {
	m := &Metrics{
		Registry: kitmetrics.New(namespace, version, db),
		logins: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "logins_total",
			Help: "Login attempts by outcome (success, failure, registered).",
		}, []string{"outcome"}),
		friendRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Name: "friend_requests_total",
			Help: "Friend request events by action (sent, accepted, removed).",
		}, []string{"action"}),
		gamesCreated: prometheus.NewCounter(prometheus.CounterOpts{
			Namespace: namespace, Subsystem: "games", Name: "created_total",
			Help: "Games created.",
		}),
		gamesFinished: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Subsystem: "games", Name: "finished_total",
			Help: "Games that ended, by final state (completed, abandoned).",
		}, []string{"state"}),
		moves: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Subsystem: "games", Name: "moves_total",
			Help: "Moves played, by type (place, exchange, pass, forfeit).",
		}, []string{"type"}),
		emotes: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Subsystem: "games", Name: "emotes_total",
			Help: "Emotes sent in games, by emote.",
		}, []string{"emote"}),
		botThinking: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace, Subsystem: "bots", Name: "thinking_seconds",
			Help:    "Time a bot needs to choose its move, by level.",
			Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2, 5, 10, 30},
		}, []string{"level"}),
		wsConnections: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace, Subsystem: "websocket", Name: "connections",
			Help: "Open websocket connections.",
		}),
		wsEvents: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Subsystem: "websocket", Name: "events_total",
			Help: "Events pushed to clients, by type and outcome (sent, dropped).",
		}, []string{"type", "outcome"}),
		pushMessages: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Subsystem: "push", Name: "messages_total",
			Help: "Push notifications per device, by kind (fcm, web), topic (turn, daily) and outcome (sent, gone, failed).",
		}, []string{"kind", "topic", "outcome"}),
	}

	m.MustRegister(
		m.logins, m.friendRequests,
		m.gamesCreated, m.gamesFinished, m.moves, m.emotes, m.botThinking,
		m.wsConnections, m.wsEvents, m.pushMessages,
	)
	return m
}

func (m *Metrics) Login(outcome string) {
	m.logins.WithLabelValues(outcome).Inc()
}

func (m *Metrics) FriendRequest(action string) {
	m.friendRequests.WithLabelValues(action).Inc()
}

func (m *Metrics) GameCreated() {
	m.gamesCreated.Inc()
}

func (m *Metrics) GameFinished(state string) {
	m.gamesFinished.WithLabelValues(state).Inc()
}

func (m *Metrics) Move(moveType string) {
	m.moves.WithLabelValues(moveType).Inc()
}

// Emote counts a sent emote. emote is one of game.Emotes, so the label
// stays small.
func (m *Metrics) Emote(emote string) {
	m.emotes.WithLabelValues(emote).Inc()
}

func (m *Metrics) BotThinking(level string, d time.Duration) {
	m.botThinking.WithLabelValues(level).Observe(d.Seconds())
}

// Push counts a push notification to one device.
func (m *Metrics) Push(kind, topic, outcome string) {
	m.pushMessages.WithLabelValues(kind, topic, outcome).Inc()
}

func (m *Metrics) WebsocketConnected(delta int) {
	m.wsConnections.Add(float64(delta))
}

func (m *Metrics) WebsocketEvent(eventType, outcome string) {
	m.wsEvents.WithLabelValues(eventType, outcome).Inc()
}
