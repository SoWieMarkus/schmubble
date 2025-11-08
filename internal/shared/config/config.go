package config

import "github.com/kelseyhightower/envconfig"

type DatabaseConfig struct {
	HostName     string `envconfig:"DB_HOST" required:"true"`
	Port         int    `envconfig:"DB_PORT" required:"true"`
	User         string `envconfig:"DB_USER" required:"true"`
	Password     string `envconfig:"DB_PASSWORD" required:"true"`
	DatabaseName string `envconfig:"DB_NAME" required:"true"`
	SSLMode      string `envconfig:"DB_SSLMODE" default:"disable"`
}

func LoadDatabaseConfig() (*DatabaseConfig, error) {
	var config DatabaseConfig
	err := envconfig.Process("", &config)
	return &config, err
}

type AuthenticationConfig struct {
	JWTSecret        string `envconfig:"JWT_SECRET" required:"true"`
	TokenExpiryHours int    `envconfig:"TOKEN_EXPIRY_HOURS" default:"24"`
}

func LoadAuthenticationConfig() (*AuthenticationConfig, error) {
	var config AuthenticationConfig
	err := envconfig.Process("", &config)
	return &config, err
}

type AdminConfig struct {
	AdminUsername string `envconfig:"ADMIN_USERNAME" required:"true"`
	AdminPassword string `envconfig:"ADMIN_PASSWORD" required:"true"`
}

func LoadAdminConfig() (*AdminConfig, error) {
	var config AdminConfig
	err := envconfig.Process("", &config)
	return &config, err
}

type Config struct {
	Database       *DatabaseConfig
	Authentication *AuthenticationConfig
	Admin          *AdminConfig
}

func LoadConfig() (*Config, error) {
	dbConfig, err := LoadDatabaseConfig()
	if err != nil {
		return nil, err
	}
	authConfig, err := LoadAuthenticationConfig()
	if err != nil {
		return nil, err
	}
	adminConfig := &AdminConfig{}
	err = envconfig.Process("", adminConfig)
	if err != nil {
		return nil, err
	}
	return &Config{
		Database:       dbConfig,
		Authentication: authConfig,
		Admin:          adminConfig,
	}, nil
}
