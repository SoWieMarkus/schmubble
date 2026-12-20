package auth

import (
	"time"

	"github.com/SoWieMarkus/schmubble/pkg/progress"
)

type ConfigResponse struct {
	// PasswordRegistrationEnabled is false when new accounts need the login
	// provider.
	PasswordRegistrationEnabled bool `json:"passwordRegistrationEnabled"`
	// PasswordLoginEnabled is false when the login provider is the only way in.
	PasswordLoginEnabled bool `json:"passwordLoginEnabled"`
	// SSOName of the login provider for the button, empty without one.
	SSOName string `json:"ssoName"`
}

type CredentialsBody struct {
	Username string `json:"username" validate:"required,max=24"  example:"markus"`
	Password string `json:"password" validate:"required,max=128" example:"correct horse battery staple"`
}

type RegisterBody struct {
	// Letters, digits, dots, dashes and underscores.
	Username string `json:"username" validate:"required,min=3,max=24,username" example:"markus"`
	Password string `json:"password" validate:"required,min=8,max=128"         example:"correct horse battery staple"`
	// Shown to other players. Defaults to the username.
	DisplayName string `json:"displayName,omitempty" validate:"omitempty,max=32" example:"Markus" binding:"optional"`
	// UI language. Defaults to en.
	Locale string `json:"locale,omitempty" validate:"omitempty,oneof=en de" example:"de" binding:"optional"`
}

type ChangePasswordBody struct {
	// Empty when the account has no password yet.
	CurrentPassword string `json:"currentPassword" validate:"max=128"`
	NewPassword     string `json:"newPassword"     validate:"required,min=8,max=128"`
}

type PasswordBody struct {
	// Empty when the account has no password.
	Password string `json:"password" validate:"max=128"`
}

type SSOStartBody struct {
	// ReturnTo is the path on the website to continue on.
	ReturnTo string `json:"returnTo" validate:"required,max=500" example:"/login"`
	// UI language of a new account. Defaults to en.
	Locale string `json:"locale,omitempty" validate:"omitempty,oneof=en de" example:"de" binding:"optional"`
}

type SSOStartResponse struct {
	// URL at the login provider the browser has to open.
	URL string `json:"url"`
}

type SSOTokenBody struct {
	// Code the app got from the browser.
	Code string `json:"code" validate:"required,max=128"`
	// Verifier whose challenge the app started the login with.
	Verifier string `json:"verifier" validate:"required,min=43,max=128"`
}

type SignInMethodsResponse struct {
	Password bool `json:"password"`
	SSO      bool `json:"sso"`
}

type MeResponse struct {
	ID          int64  `json:"id"          example:"1"`
	Username    string `json:"username"    example:"markus"`
	DisplayName string `json:"displayName" example:"Markus"`
	Avatar      string `json:"avatar"      example:"default"`
	Skin        string `json:"skin"        example:"default"`
	Locale      string `json:"locale"      example:"de" enums:"en,de"`
	// Total experience points, earned with medals in levels and games.
	XP int `json:"xp" example:"340"`
	// Level computed from XP, see GET /progress.
	Level     int       `json:"level"     example:"3"`
	CreatedAt time.Time `json:"createdAt"`
}

type TokenResponse struct {
	// Session token, send it as "Authorization: Bearer <token>".
	Token string `json:"token"`
	// When the session ends unless it is used. Every use moves it further.
	ExpiresAt time.Time  `json:"expiresAt"`
	User      MeResponse `json:"user"`
}

type SessionResponse struct {
	ID         int64     `json:"id"`
	UserAgent  string    `json:"userAgent"`
	IP         string    `json:"ip"`
	CreatedAt  time.Time `json:"createdAt"`
	LastSeenAt time.Time `json:"lastSeenAt"`
	// Current marks the session of this request.
	Current bool `json:"current"`
}

func toTokenResponse(issued Issued) TokenResponse {
	return TokenResponse{Token: issued.Token, ExpiresAt: issued.ExpiresAt, User: ToMeResponse(issued.Identity)}
}

// ToMeResponse is exported for the user package, which returns the updated
// account after a profile change.
func ToMeResponse(id Identity) MeResponse {
	return MeResponse{
		ID:          id.UserID,
		Username:    id.Username,
		DisplayName: id.DisplayName,
		Avatar:      id.Avatar,
		Skin:        id.Skin,
		Locale:      id.Locale,
		XP:          id.XP,
		Level:       progress.Level(id.XP).Level,
		CreatedAt:   id.CreatedAt,
	}
}
