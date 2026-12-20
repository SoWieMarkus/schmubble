package app

import "testing"

func TestPasswordRegistrationNeedsAProvider(t *testing.T) {
	t.Setenv("PASSWORD_REGISTRATION_ENABLED", "false")
	if _, err := loadConfig(); err == nil {
		t.Fatal("nobody could create an account, expected an error")
	}
	t.Setenv("OIDC_ISSUER", "https://id.example")
	t.Setenv("OIDC_CLIENT_ID", "app")
	t.Setenv("OIDC_CLIENT_SECRET", "secret")
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PasswordRegistrationEnabled {
		t.Fatal("the flag was ignored")
	}
}

func TestPasswordLoginDisabled(t *testing.T) {
	t.Setenv("OIDC_ISSUER", "https://id.example")
	t.Setenv("OIDC_CLIENT_ID", "app")
	t.Setenv("OIDC_CLIENT_SECRET", "secret")
	t.Setenv("PASSWORD_LOGIN_ENABLED", "false")
	if _, err := loadConfig(); err == nil {
		t.Fatal("new accounts could not log in again, expected an error")
	}
	t.Setenv("PASSWORD_REGISTRATION_ENABLED", "false")
	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.PasswordLoginEnabled {
		t.Fatal("the flag was ignored")
	}
}

func TestOldRegistrationVariableIsRejected(t *testing.T) {
	t.Setenv("REGISTRATION_ENABLED", "false")
	if _, err := loadConfig(); err == nil {
		t.Fatal("the registration would silently be open, expected an error")
	}
}
