package app

import (
	"net/http"
	"testing"
)

func TestPushFlow(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	anna := newClient(t, srv)
	if code := anna.do("GET", "/push", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("anonymous: %d", code)
	}
	anna.do("POST", "/auth/register", `{"username":"anna","password":"correct horse"}`, nil)

	type status struct {
		Settings struct {
			Turns     bool   `json:"turns"`
			Invites   bool   `json:"invites"`
			Daily     bool   `json:"daily"`
			DailyTime string `json:"dailyTime"`
			TimeZone  string `json:"timeZone"`
		} `json:"settings"`
		Subscribed   bool   `json:"subscribed"`
		FCM          bool   `json:"fcm"`
		WebPublicKey string `json:"webPublicKey"`
	}
	get := func() status {
		t.Helper()
		var s status
		if code := anna.do("GET", "/push", "", &s); code != http.StatusOK {
			t.Fatalf("status: %d", code)
		}
		return s
	}
	if s := get(); !s.Settings.Turns || !s.Settings.Invites || !s.Settings.Daily || s.Settings.DailyTime != "19:00" || s.Subscribed || s.FCM || s.WebPublicKey == "" {
		t.Fatalf("unexpected defaults %+v", s)
	}

	// A real key pair of a browser is not needed, any point of the curve is.
	const browser = `{"kind":"web","endpoint":"https://push.example/x","p256dh":"BGsX0fLhLEJH-Lzm5WOkQPJ3A32BLeszoPShOUXYmMKWT-NC4v4af5uO5-tKfA-eFivOM1drMV7Oy7ZAaDe_UfU","auth":"AAAAAAAAAAAAAAAAAAAAAA","timeZone":"Europe/Berlin"}`
	if code := anna.do("PUT", "/push/subscription", browser, nil); code != http.StatusNoContent {
		t.Fatalf("subscribe: %d", code)
	}
	if s := get(); !s.Subscribed || s.Settings.TimeZone != "Europe/Berlin" {
		t.Fatalf("after subscribing: %+v", s)
	}
	if code := anna.do("PUT", "/push/subscription", `{"kind":"fcm","endpoint":"x","timeZone":"UTC"}`, nil); code != http.StatusConflict {
		t.Fatalf("fcm without firebase: %d", code)
	}

	if code := anna.do("PUT", "/push/settings", `{"turns":false,"daily":true,"dailyTime":"07:05","timeZone":"Europe/Berlin"}`, nil); code != http.StatusNoContent {
		t.Fatalf("settings: %d", code)
	}
	// An older app does not know about invitations.
	if s := get(); s.Settings.Turns || !s.Settings.Invites || s.Settings.DailyTime != "07:05" {
		t.Fatalf("after saving: %+v", s)
	}
	anna.do("PUT", "/push/settings", `{"turns":true,"invites":false,"daily":true,"dailyTime":"07:05","timeZone":"UTC"}`, nil)
	if s := get(); !s.Settings.Turns || s.Settings.Invites {
		t.Fatalf("after turning invitations off: %+v", s)
	}
	if code := anna.do("PUT", "/push/settings", `{"dailyTime":"25:00","timeZone":"UTC"}`, nil); code != http.StatusBadRequest {
		t.Fatalf("bad time: %d", code)
	}

	if code := anna.do("DELETE", "/push/subscription", "", nil); code != http.StatusNoContent {
		t.Fatalf("unsubscribe: %d", code)
	}
	if s := get(); s.Subscribed {
		t.Fatal("still subscribed")
	}
}
