package push

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"
)

var message = Message{Topic: TopicTurn, Title: "Title", Body: "Body", Tag: "game-7", Path: "/games/7", TTL: time.Hour, Urgent: true}

func TestFCM(t *testing.T) {
	t.Parallel()
	status, answer := http.StatusOK, `{}`
	var path string
	var got fcmRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	defer srv.Close()
	f := newFCM(srv.Client(), srv.URL, "my-project")

	if err := f.Send(context.Background(), Target{Endpoint: "installation"}, message); err != nil {
		t.Fatal(err)
	}
	m := got.Message
	if path != "/v1/projects/my-project/messages:send" || m.FID != "installation" || m.Data["path"] != "/games/7" || m.Android.Priority != "HIGH" || m.Android.TTL != "3600s" {
		t.Fatalf("unexpected request %s %+v", path, m)
	}

	status, answer = http.StatusNotFound, `{"error":{"status":"NOT_FOUND","details":[{"errorCode":"UNREGISTERED"}]}}`
	if err := f.Send(context.Background(), Target{Endpoint: "installation"}, message); !errors.Is(err, ErrGone) {
		t.Fatalf("unregistered: got %v", err)
	}
	// A wrong project id must not delete every device.
	status, answer = http.StatusNotFound, `{"error":{"status":"NOT_FOUND"}}`
	if err := f.Send(context.Background(), Target{Endpoint: "installation"}, message); err == nil || errors.Is(err, ErrGone) {
		t.Fatalf("unknown project: got %v", err)
	}
}

func TestWeb(t *testing.T) {
	t.Parallel()
	keys, err := LoadVAPIDKeys(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	browser, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	status := http.StatusCreated
	var header http.Header
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header = r.Header
		w.WriteHeader(status)
	}))
	defer srv.Close()
	target := Target{
		Endpoint: srv.URL + "/x",
		P256dh:   base64.RawURLEncoding.EncodeToString(browser.PublicKey().Bytes()),
		Auth:     base64.RawURLEncoding.EncodeToString(make([]byte, 16)),
	}

	w := NewWeb(keys, "schmubble.example")
	// The test server is on this machine, which clients must not reach.
	if err := w.Send(context.Background(), target, message); err == nil || !strings.Contains(err.Error(), "not a public address") {
		t.Fatalf("private address: got %v", err)
	}
	w.client = srv.Client()
	if err := w.Send(context.Background(), target, message); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(header.Get("Authorization"), "vapid ") || header.Get("Content-Encoding") != "aes128gcm" ||
		header.Get("TTL") != "3600" || header.Get("Urgency") != "high" || header.Get("Topic") != "game-7" {
		t.Fatalf("unexpected headers %v", header)
	}
	status = http.StatusGone
	if err := w.Send(context.Background(), target, message); !errors.Is(err, ErrGone) {
		t.Fatalf("gone: got %v", err)
	}
}

func TestVAPIDKeysAreKept(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	first, err := LoadVAPIDKeys(dir)
	if err != nil {
		t.Fatal(err)
	}
	second, err := LoadVAPIDKeys(dir)
	if err != nil || first != second {
		t.Fatalf("keys changed: %v, %v, %v", first, second, err)
	}
}

func TestPublicAddress(t *testing.T) {
	t.Parallel()
	for address, want := range map[string]bool{
		"8.8.8.8": true, "2001:4860:4860::8888": true,
		"127.0.0.1": false, "10.0.0.1": false, "192.168.1.1": false, "169.254.169.254": false, "100.64.0.1": false,
		"0.0.0.0": false, "::1": false, "fd00::1": false, "fe80::1": false, "::ffff:127.0.0.1": false,
	} {
		if got := publicAddress(netip.MustParseAddr(address)); got != want {
			t.Errorf("%s: got %v", address, got)
		}
	}
}
