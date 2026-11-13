// Package metrics exposes Prometheus metrics for HTTP traffic, the database
// pool, websockets and business events like logins, games, moves and bots.
package metrics

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const namespace = "schmubble"

type Metrics struct {
	registry *prometheus.Registry

	httpRequests *prometheus.CounterVec
	httpDuration *prometheus.HistogramVec
	httpInFlight prometheus.Gauge

	logins         *prometheus.CounterVec
	friendRequests *prometheus.CounterVec

	gamesCreated  prometheus.Counter
	gamesFinished *prometheus.CounterVec
	moves         *prometheus.CounterVec
	botThinking   *prometheus.HistogramVec
	wsConnections prometheus.Gauge
	wsEvents      *prometheus.CounterVec
}

// New registers all collectors on a fresh registry. db may be nil, which is
// handy in tests.
func New(version string, db *sql.DB) *Metrics {
	reg := prometheus.NewRegistry()
	m := &Metrics{
		registry: reg,
		httpRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: namespace, Subsystem: "http", Name: "requests_total",
			Help: "HTTP requests by route, method and status code.",
		}, []string{"route", "method", "status"}),
		httpDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: namespace, Subsystem: "http", Name: "request_duration_seconds",
			Help:    "HTTP request latency by route and method.",
			Buckets: prometheus.DefBuckets,
		}, []string{"route", "method"}),
		httpInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: namespace, Subsystem: "http", Name: "requests_in_flight",
			Help: "HTTP requests currently being served.",
		}),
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
	}

	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Namespace: namespace, Name: "build_info",
			Help:        "Build information, always 1.",
			ConstLabels: prometheus.Labels{"version": version},
		}, func() float64 { return 1 }),
		m.httpRequests, m.httpDuration, m.httpInFlight,
		m.logins, m.friendRequests,
		m.gamesCreated, m.gamesFinished, m.moves, m.botThinking,
		m.wsConnections, m.wsEvents,
	)
	if db != nil {
		reg.MustRegister(collectors.NewDBStatsCollector(db, namespace))
	}
	return m
}

// Handler serves the metrics in the Prometheus exposition format.
func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{Registry: m.registry})
}

// Middleware records request metrics. It labels by chi route pattern instead
// of raw path to keep cardinality bounded.
func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		m.httpInFlight.Inc()
		defer m.httpInFlight.Dec()

		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)

		route := "unmatched"
		if rc := chi.RouteContext(r.Context()); rc != nil && rc.RoutePattern() != "" {
			route = rc.RoutePattern()
		}
		m.httpRequests.WithLabelValues(route, r.Method, strconv.Itoa(ww.Status())).Inc()
		m.httpDuration.WithLabelValues(route, r.Method).Observe(time.Since(start).Seconds())
	})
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

func (m *Metrics) BotThinking(level string, d time.Duration) {
	m.botThinking.WithLabelValues(level).Observe(d.Seconds())
}

func (m *Metrics) WebsocketConnected(delta int) {
	m.wsConnections.Add(float64(delta))
}

func (m *Metrics) WebsocketEvent(eventType, outcome string) {
	m.wsEvents.WithLabelValues(eventType, outcome).Inc()
}
