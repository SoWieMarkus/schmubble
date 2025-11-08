package config

import (
	"reflect"
	"testing"
)

func Test_LoadDatabaseConfig(t *testing.T) {
	tests := []struct {
		Name        string
		EnvVars     map[string]string
		Expected    *DatabaseConfig
		ExpectError bool
	}{
		{
			Name: "Set all variables",
			EnvVars: map[string]string{
				"DB_HOST":     "db.example.com",
				"DB_PORT":     "6543",
				"DB_USER":     "envuser",
				"DB_PASSWORD": "secret",
				"DB_NAME":     "envdb",
				"DB_SSLMODE":  "require",
			},
			Expected: &DatabaseConfig{
				HostName:     "db.example.com",
				Port:         6543,
				User:         "envuser",
				Password:     "secret",
				DatabaseName: "envdb",
				SSLMode:      "require",
			},
			ExpectError: false,
		},
		{
			Name: "Required DB_USER missing",
			EnvVars: map[string]string{
				"DB_HOST":     "db.example.com",
				"DB_PORT":     "6543",
				"DB_PASSWORD": "secret",
				"DB_NAME":     "envdb",
				"DB_SSLMODE":  "require",
			},
			Expected:    &DatabaseConfig{},
			ExpectError: true,
		},
		{
			Name: "Required DB_HOST missing",
			EnvVars: map[string]string{
				"DB_PORT":     "6543",
				"DB_USER":     "envuser",
				"DB_PASSWORD": "secret",
				"DB_NAME":     "envdb",
				"DB_SSLMODE":  "require",
			},
			Expected:    &DatabaseConfig{},
			ExpectError: true,
		},
		{
			Name: "Required DB_PORT missing",
			EnvVars: map[string]string{
				"DB_HOST":     "db.example.com",
				"DB_USER":     "envuser",
				"DB_PASSWORD": "secret",
				"DB_NAME":     "envdb",
				"DB_SSLMODE":  "require",
			},
			Expected:    &DatabaseConfig{},
			ExpectError: true,
		},
		{
			Name: "Required DB_PASSWORD missing",
			EnvVars: map[string]string{
				"DB_HOST":    "db.example.com",
				"DB_PORT":    "6543",
				"DB_USER":    "envuser",
				"DB_NAME":    "envdb",
				"DB_SSLMODE": "require",
			},
			Expected:    &DatabaseConfig{},
			ExpectError: true,
		},
		{
			Name: "Required DB_NAME missing",
			EnvVars: map[string]string{
				"DB_HOST":     "db.example.com",
				"DB_PORT":     "6543",
				"DB_USER":     "envuser",
				"DB_PASSWORD": "secret",
				"DB_SSLMODE":  "require",
			},
			Expected:    &DatabaseConfig{},
			ExpectError: true,
		},
		{
			Name: "Optional DB_SSLMODE missing",
			EnvVars: map[string]string{
				"DB_HOST":     "db.example.com",
				"DB_PORT":     "6543",
				"DB_USER":     "envuser",
				"DB_PASSWORD": "secret",
				"DB_NAME":     "envdb",
			},
			Expected: &DatabaseConfig{
				HostName:     "db.example.com",
				Port:         6543,
				User:         "envuser",
				Password:     "secret",
				DatabaseName: "envdb",
				// Default to disable
				SSLMode: "disable",
			},
			ExpectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			// Set environment variables
			for key, value := range tt.EnvVars {
				t.Setenv(key, value)
			}

			config, err := LoadDatabaseConfig()
			if tt.ExpectError != (err != nil) {
				t.Errorf("Expected error: %v, but got error: %v", tt.ExpectError, err)
			}

			if tt.ExpectError {
				return
			}

			if !reflect.DeepEqual(config, tt.Expected) {
				t.Errorf("Expected config %+v but got %+v", tt.Expected, config)
			}
		})
	}
}

func Test_loadAuthenticationConfig(t *testing.T) {
	tests := []struct {
		Name        string
		EnvVars     map[string]string
		Expected    *AuthenticationConfig
		ExpectError bool
	}{
		{
			Name: "Set JWT_SECRET",
			EnvVars: map[string]string{
				"JWT_SECRET": "mysecretkey",
			},
			Expected: &AuthenticationConfig{
				JWTSecret:        "mysecretkey",
				TokenExpiryHours: 24,
			},
			ExpectError: false,
		},
		{
			Name:        "Missing JWT_SECRET",
			EnvVars:     map[string]string{},
			Expected:    &AuthenticationConfig{},
			ExpectError: true,
		},
		{
			Name: "Set JWT_SECRET with default TokenExpiryHours",
			EnvVars: map[string]string{
				"JWT_SECRET":         "mysecretkey",
				"TOKEN_EXPIRY_HOURS": "72",
			},
			Expected: &AuthenticationConfig{
				JWTSecret:        "mysecretkey",
				TokenExpiryHours: 72,
			},
			ExpectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			// Set environment variables
			for key, value := range tt.EnvVars {
				t.Setenv(key, value)
			}

			config, err := LoadAuthenticationConfig()
			if tt.ExpectError != (err != nil) {
				t.Errorf("Expected error: %v, but got error: %v", tt.ExpectError, err)
			}

			if tt.ExpectError {
				return
			}

			if !reflect.DeepEqual(config, tt.Expected) {
				t.Errorf("Expected config %+v but got %+v", tt.Expected, config)
			}
		})
	}
}

func Test_LoadAdminConfig(t *testing.T) {
	tests := []struct {
		Name        string
		EnvVars     map[string]string
		Expected    *AdminConfig
		ExpectError bool
	}{
		{
			Name: "Set all variables",
			EnvVars: map[string]string{
				"ADMIN_USERNAME": "admin",
				"ADMIN_PASSWORD": "password123",
			},
			Expected: &AdminConfig{
				AdminUsername: "admin",
				AdminPassword: "password123",
			},
			ExpectError: false,
		},
		{
			Name: "Required ADMIN_USERNAME missing",
			EnvVars: map[string]string{
				"ADMIN_PASSWORD": "password123",
			},
			Expected:    &AdminConfig{},
			ExpectError: true,
		},
		{
			Name: "Required ADMIN_PASSWORD missing",
			EnvVars: map[string]string{
				"ADMIN_USERNAME": "admin",
			},
			Expected:    &AdminConfig{},
			ExpectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.Name, func(t *testing.T) {
			// Set environment variables
			for key, value := range tt.EnvVars {
				t.Setenv(key, value)
			}

			config, err := LoadAdminConfig()
			if tt.ExpectError != (err != nil) {
				t.Errorf("Expected error: %v, but got error: %v", tt.ExpectError, err)
			}

			if tt.ExpectError {
				return
			}

			if !reflect.DeepEqual(config, tt.Expected) {
				t.Errorf("Expected config %+v but got %+v", tt.Expected, config)
			}
		})
	}
}

func Test_LoadConfig(t *testing.T) {
	// Set environment variables for both database and authentication
	t.Setenv("DB_HOST", "db.example.com")
	t.Setenv("DB_PORT", "6543")
	t.Setenv("DB_USER", "envuser")
	t.Setenv("DB_PASSWORD", "secret")
	t.Setenv("DB_NAME", "envdb")
	t.Setenv("DB_SSLMODE", "require")
	t.Setenv("JWT_SECRET", "mysecretkey")
	t.Setenv("TOKEN_EXPIRY_HOURS", "24")
	t.Setenv("ADMIN_USERNAME", "admin")
	t.Setenv("ADMIN_PASSWORD", "password123")

	expectedDatabaseConfig := &DatabaseConfig{
		HostName:     "db.example.com",
		Port:         6543,
		User:         "envuser",
		Password:     "secret",
		DatabaseName: "envdb",
		SSLMode:      "require",
	}

	expectedAuthenticationConfig := &AuthenticationConfig{
		JWTSecret:        "mysecretkey",
		TokenExpiryHours: 24,
	}

	expectedAdminConfig := &AdminConfig{
		AdminUsername: "admin",
		AdminPassword: "password123",
	}

	config, err := LoadConfig()
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	if !reflect.DeepEqual(config.Database, expectedDatabaseConfig) {
		t.Errorf("Expected database config %+v but got %+v", expectedDatabaseConfig, config.Database)
	}

	if !reflect.DeepEqual(config.Authentication, expectedAuthenticationConfig) {
		t.Errorf("Expected authentication config %+v but got %+v", expectedAuthenticationConfig, config.Authentication)
	}

	if !reflect.DeepEqual(config.Admin, expectedAdminConfig) {
		t.Errorf("Expected admin config %+v but got %+v", expectedAdminConfig, config.Admin)
	}
}
