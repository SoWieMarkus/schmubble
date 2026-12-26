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

	SessionTTL time.Duration `env:"SESSION_TTL" envDefault:"720h"`
	// PasswordRegistrationEnabled allows anyone who reaches the site to create
	// an account with a username and password. Without it new accounts only
	// come from the OpenID Connect provider. Existing passwords keep working.
	PasswordRegistrationEnabled bool `env:"PASSWORD_REGISTRATION_ENABLED" envDefault:"true"`
	// PasswordLoginEnabled allows logging in with a username and password.
	// Without it the OpenID Connect provider is the only way in, accounts that
	// are not linked with it are locked out.
	PasswordLoginEnabled bool `env:"PASSWORD_LOGIN_ENABLED" envDefault:"true"`
	// OIDCIssuer enables the login through an OpenID Connect provider next
	// to the password login. The provider needs the redirect URL
	// PUBLIC_URL + /api/v1/auth/sso/callback.
	OIDCIssuer       string `env:"OIDC_ISSUER"`
	OIDCClientID     string `env:"OIDC_CLIENT_ID"`
	OIDCClientSecret string `env:"OIDC_CLIENT_SECRET"`
	// OIDCName is how the website and the app call the provider.
	OIDCName string `env:"OIDC_NAME" envDefault:"SSO"`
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

	// FCMCredentialsFile is the key of a Firebase service account (JSON). It
	// enables notifications in the Android app. Browsers need no
	// configuration, their keys are created in DataDir.
	FCMCredentialsFile string `env:"FCM_CREDENTIALS_FILE"`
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
	return c.validateOIDC()
}

func (c Config) validateOIDC() error {
	if (c.OIDCIssuer == "") != (c.OIDCClientID == "") || (c.OIDCIssuer == "") != (c.OIDCClientSecret == "") {
		return errors.New("set all of OIDC_ISSUER, OIDC_CLIENT_ID and OIDC_CLIENT_SECRET, or none")
	}
	if !c.PasswordLoginEnabled && c.PasswordRegistrationEnabled {
		return errors.New("PASSWORD_LOGIN_ENABLED=false needs PASSWORD_REGISTRATION_ENABLED=false, otherwise new accounts could not log in again")
	}
	if c.OIDCIssuer == "" {
		if !c.PasswordRegistrationEnabled {
			return errors.New("PASSWORD_REGISTRATION_ENABLED=false needs OIDC_ISSUER, otherwise nobody could create an account")
		}
		return nil
	}
	issuer, err := url.Parse(c.OIDCIssuer)
	if err != nil || issuer.Host == "" || (issuer.Scheme != "https" && issuer.Scheme != "http") {
		return errors.New("OIDC_ISSUER must be an http or https URL")
	}
	if c.SecureCookies() && issuer.Scheme != "https" {
		return errors.New("OIDC_ISSUER must be https when PUBLIC_URL is")
	}
	if c.OIDCName == "" {
		return errors.New("OIDC_NAME must not be empty")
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
