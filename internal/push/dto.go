package push

import (
	"fmt"
	"time"
)

type SettingsResponse struct {
	// Notify when it is the user's turn in a game with other people.
	Turns bool `json:"turns"`
	// Remind of the daily challenge when it was not played yet.
	Daily bool `json:"daily"`
	// Local time of the daily reminder, HH:MM.
	DailyTime string `json:"dailyTime" example:"19:00"`
	// IANA time zone of dailyTime.
	TimeZone string `json:"timeZone" example:"Europe/Berlin"`
}

type StatusResponse struct {
	Settings SettingsResponse `json:"settings"`
	// Whether this device (the session) gets notifications.
	Subscribed bool `json:"subscribed"`
	// Whether the server can reach the Android app (fcm).
	FCM bool `json:"fcm"`
	// Key browsers subscribe with (applicationServerKey).
	WebPublicKey string `json:"webPublicKey" example:"BNc..."`
}

type SettingsBody struct {
	Turns     bool   `json:"turns"`
	Daily     bool   `json:"daily"`
	DailyTime string `json:"dailyTime" validate:"required,max=5"  example:"19:00"`
	TimeZone  string `json:"timeZone"  validate:"required,max=64" example:"Europe/Berlin"`
}

type SubscriptionBody struct {
	Kind string `json:"kind" validate:"required,oneof=fcm web" enums:"fcm,web" example:"web"`
	// The registration token of the app or the push URL of the browser.
	Endpoint string `json:"endpoint" validate:"required,max=2048"`
	// Keys of the browser, base64url. Only for kind web.
	P256dh   string `json:"p256dh,omitempty" validate:"max=128" binding:"optional"`
	Auth     string `json:"auth,omitempty"   validate:"max=64"  binding:"optional"`
	TimeZone string `json:"timeZone" validate:"required,max=64" example:"Europe/Berlin"`
}

const timeLayout = "15:04"

func toStatusResponse(s Status, webPublicKey string) StatusResponse {
	return StatusResponse{
		Settings: SettingsResponse{
			Turns:     s.Settings.Turns,
			Daily:     s.Settings.Daily,
			DailyTime: fmt.Sprintf("%02d:%02d", s.Settings.DailyMinute/60, s.Settings.DailyMinute%60),
			TimeZone:  s.Settings.TimeZone,
		},
		Subscribed:   s.Subscribed,
		FCM:          s.FCM,
		WebPublicKey: webPublicKey,
	}
}

func (b SettingsBody) settings() (Settings, error) {
	t, err := time.Parse(timeLayout, b.DailyTime)
	if err != nil {
		return Settings{}, ErrInvalidTime
	}
	return Settings{Turns: b.Turns, Daily: b.Daily, DailyMinute: t.Hour()*60 + t.Minute(), TimeZone: b.TimeZone}, nil
}
