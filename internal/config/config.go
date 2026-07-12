package config

import (
	"fmt"
	"time"

	"github.com/kelseyhightower/envconfig"
)

// Config holds all configuration for the application, loaded from the environment.
type Config struct {
	HTTP      HTTPConfig
	Database  DatabaseConfig
	Auth      AuthConfig
	RateLimit RateLimitConfig
}

type HTTPConfig struct {
	// Address the HTTP server listens on, e.g. ":8080".
	Addr string `envconfig:"HTTP_ADDR" default:":8080"`
	// AllowedOrigins for CORS (comma-separated), e.g. "http://localhost:4200".
	AllowedOrigins []string `envconfig:"HTTP_ALLOWED_ORIGINS" default:"http://localhost:4200"`
	// ReadTimeout for incoming requests.
	ReadTimeout time.Duration `envconfig:"HTTP_READ_TIMEOUT" default:"15s"`
	// WriteTimeout for outgoing responses. Note: keep high or 0 for WebSocket routes.
	WriteTimeout time.Duration `envconfig:"HTTP_WRITE_TIMEOUT" default:"15s"`
	// IdleTimeout for keep-alive connections.
	IdleTimeout time.Duration `envconfig:"HTTP_IDLE_TIMEOUT" default:"60s"`
	// ShutdownTimeout is how long graceful shutdown waits for in-flight requests.
	ShutdownTimeout time.Duration `envconfig:"HTTP_SHUTDOWN_TIMEOUT" default:"20s"`
}

type DatabaseConfig struct {
	Host     string `envconfig:"DB_HOST" required:"true"`
	Port     int    `envconfig:"DB_PORT" default:"5432"`
	User     string `envconfig:"DB_USER" required:"true"`
	Password string `envconfig:"DB_PASSWORD" required:"true"`
	Name     string `envconfig:"DB_NAME" required:"true"`
	SSLMode  string `envconfig:"DB_SSLMODE" default:"disable"`
	// MaxConns is the maximum size of the connection pool.
	MaxConns int32 `envconfig:"DB_MAX_CONNS" default:"10"`
}

// DSN returns a pgx-compatible connection string.
func (c DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.User, c.Password, c.Host, c.Port, c.Name, c.SSLMode,
	)
}

type AuthConfig struct {
	// JWTSecret signs access tokens. Must be strong and kept out of the repo.
	JWTSecret string `envconfig:"JWT_SECRET" required:"true"`
	// AccessTokenTTL is how long an access token is valid.
	AccessTokenTTL time.Duration `envconfig:"ACCESS_TOKEN_TTL" default:"15m"`
	// RefreshTokenTTL is how long a refresh token is valid.
	RefreshTokenTTL time.Duration `envconfig:"REFRESH_TOKEN_TTL" default:"720h"`
}

// RateLimitConfig tunes the token-bucket rate limiters.
type RateLimitConfig struct {
	// AuthRPS / AuthBurst limit unauthenticated auth endpoints per client IP.
	AuthRPS   float64 `envconfig:"RATE_LIMIT_AUTH_RPS" default:"1"`
	AuthBurst int     `envconfig:"RATE_LIMIT_AUTH_BURST" default:"5"`
	// MoveRPS / MoveBurst limit move submissions per authenticated user.
	MoveRPS   float64 `envconfig:"RATE_LIMIT_MOVE_RPS" default:"5"`
	MoveBurst int     `envconfig:"RATE_LIMIT_MOVE_BURST" default:"10"`
}

// Load reads configuration from the environment.
func Load() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("", &cfg); err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	return &cfg, nil
}
