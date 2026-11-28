package app

// This file loads the service configuration from environment variables.

import (
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"path/filepath"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	HTTPAddr    string     `env:"HTTP_ADDR"    envDefault:":8080"`
	MetricsAddr string     `env:"METRICS_ADDR" envDefault:":9091"`
	LogLevel    slog.Level `env:"LOG_LEVEL"    envDefault:"info"`
	LogFormat   string     `env:"LOG_FORMAT"   envDefault:"json"`

	// DataDir holds the SQLite database. It must be writable and should be
	// on a persistent volume.
	DataDir string `env:"DATA_DIR" envDefault:"data"`

	// DailyDir holds the daily challenges written by tools/level_generator
	// -daily, one file per language and day (<dir>/<language>/<date>.json).
	// It is read only and usually a mounted volume.
	DailyDir string `env:"DAILY_DIR" envDefault:"daily"`

	// PublicURL is where users reach the website. Its scheme decides
	// whether cookies are marked Secure, its origin is trusted for
	// cross origin requests.
	PublicURL *url.URL `env:"PUBLIC_URL" envDefault:"http://localhost:5173"`

	// RegistrationEnabled allows anyone who reaches the site to create an
	// account.
	RegistrationEnabled bool          `env:"REGISTRATION_ENABLED" envDefault:"true"`
	SessionTTL          time.Duration `env:"SESSION_TTL"          envDefault:"720h"`
	// LoginRateLimit is the number of login and register attempts per IP
	// and minute.
	LoginRateLimit int `env:"LOGIN_RATE_LIMIT" envDefault:"10"`
	// TrustProxyHeaders uses X-Forwarded-For / X-Real-IP as client IP. Only
	// enable it behind a reverse proxy that sets these headers.
	TrustProxyHeaders bool `env:"TRUST_PROXY_HEADERS" envDefault:"false"`

	// BotWorkers is the number of bot turns computed at the same time.
	BotWorkers int `env:"BOT_WORKERS" envDefault:"2"`
	// Bots wait a random time between these bounds before they move, so
	// they do not answer instantly.
	BotMinDelay time.Duration `env:"BOT_MIN_DELAY" envDefault:"1500ms"`
	BotMaxDelay time.Duration `env:"BOT_MAX_DELAY" envDefault:"4s"`
}

// loadConfig parses the environment and validates the result.
func loadConfig() (Config, error) {
	cfg, err := env.ParseAs[Config]()
	if err != nil {
		return Config{}, fmt.Errorf("parse environment: %w", err)
	}
	return cfg, cfg.validate()
}

func (c Config) validate() error {
	if c.PublicURL.Scheme != "http" && c.PublicURL.Scheme != "https" {
		return errors.New("PUBLIC_URL must be an http or https URL")
	}
	if c.SessionTTL < time.Hour {
		return errors.New("SESSION_TTL must be at least one hour")
	}
	if c.LoginRateLimit < 0 {
		return errors.New("LOGIN_RATE_LIMIT must not be negative")
	}
	if c.BotWorkers < 1 {
		return errors.New("BOT_WORKERS must be at least 1")
	}
	if c.BotMinDelay < 0 || c.BotMaxDelay < c.BotMinDelay {
		return errors.New("BOT_MIN_DELAY must not be negative and not above BOT_MAX_DELAY")
	}
	if c.LogFormat != "json" && c.LogFormat != "text" {
		return errors.New("LOG_FORMAT must be json or text")
	}
	return nil
}

// SecureCookies reports whether cookies must only be sent over HTTPS.
func (c Config) SecureCookies() bool {
	return c.PublicURL.Scheme == "https"
}

// PublicOrigin is scheme://host[:port] of the website.
func (c Config) PublicOrigin() string {
	return c.PublicURL.Scheme + "://" + c.PublicURL.Host
}

func (c Config) DatabasePath() string {
	return filepath.Join(c.DataDir, "schmubble.db")
}
