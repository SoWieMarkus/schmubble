package push

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	webpush "github.com/SherClockHolmes/webpush-go"
)

// vapidFile keeps the keys of the server in the data directory.
const vapidFile = "vapid.json"

// VAPIDKeys identify this server to the push services of browsers. Browsers
// bind their subscription to the public key, new keys lose all of them.
type VAPIDKeys struct {
	Public  string `json:"publicKey"`
	Private string `json:"privateKey"`
}

// LoadVAPIDKeys reads the keys from dir. The first start creates them.
func LoadVAPIDKeys(dir string) (VAPIDKeys, error) {
	path := filepath.Join(dir, vapidFile)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return createVAPIDKeys(path)
	}
	if err != nil {
		return VAPIDKeys{}, fmt.Errorf("read vapid keys: %w", err)
	}
	var keys VAPIDKeys
	if err := json.Unmarshal(raw, &keys); err != nil {
		return VAPIDKeys{}, fmt.Errorf("parse %s: %w", path, err)
	}
	if keys.Public == "" || keys.Private == "" {
		return VAPIDKeys{}, fmt.Errorf("%s has no keys", path)
	}
	return keys, nil
}

func createVAPIDKeys(path string) (VAPIDKeys, error) {
	private, public, err := webpush.GenerateVAPIDKeys()
	if err != nil {
		return VAPIDKeys{}, fmt.Errorf("generate vapid keys: %w", err)
	}
	keys := VAPIDKeys{Public: public, Private: private}
	raw, err := json.Marshal(keys)
	if err != nil {
		return VAPIDKeys{}, fmt.Errorf("encode vapid keys: %w", err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return VAPIDKeys{}, fmt.Errorf("write vapid keys: %w", err)
	}
	return keys, nil
}

// Web sends messages to browsers.
type Web struct {
	client *http.Client
	keys   VAPIDKeys
	// contact is a URL push services can reach the operator at.
	contact string
}

// NewWeb creates the sender. host is the one of the website.
func NewWeb(keys VAPIDKeys, host string) *Web {
	// The push URLs come from clients. They must not make the server talk to
	// its own network, also not through DNS or a redirect.
	dialer := &net.Dialer{Timeout: 5 * time.Second, Control: func(_, address string, _ syscall.RawConn) error {
		addr, err := netip.ParseAddrPort(address)
		if err != nil {
			return err
		}
		if !publicAddress(addr.Addr()) {
			return fmt.Errorf("%s is not a public address", addr.Addr())
		}
		return nil
	}}
	return &Web{
		client: &http.Client{
			Timeout:       sendTimeout,
			Transport:     &http.Transport{DialContext: dialer.DialContext, ForceAttemptHTTP2: true, TLSHandshakeTimeout: 5 * time.Second, IdleConnTimeout: 90 * time.Second},
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		keys:    keys,
		contact: "https://" + host,
	}
}

// sharedAddresses (carrier grade NAT) is private too, but not to netip.
var sharedAddresses = netip.MustParsePrefix("100.64.0.0/10")

func publicAddress(a netip.Addr) bool {
	a = a.Unmap()
	return a.IsGlobalUnicast() && !a.IsPrivate() && !sharedAddresses.Contains(a)
}

// Send implements Sender.
func (w *Web) Send(ctx context.Context, t Target, m Message) error {
	body, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("encode web push message: %w", err)
	}
	urgency := webpush.UrgencyNormal
	if m.Urgent {
		urgency = webpush.UrgencyHigh
	}
	res, err := webpush.SendNotificationWithContext(ctx, body, &webpush.Subscription{
		Endpoint: t.Endpoint,
		Keys:     webpush.Keys{P256dh: t.P256dh, Auth: t.Auth},
	}, &webpush.Options{
		HTTPClient:      w.client,
		Subscriber:      w.contact,
		Topic:           m.Tag,
		TTL:             int(m.TTL.Seconds()),
		Urgency:         urgency,
		VAPIDPublicKey:  w.keys.Public,
		VAPIDPrivateKey: w.keys.Private,
	})
	if err != nil {
		return fmt.Errorf("web push: %w", err)
	}
	defer res.Body.Close() //nolint:errcheck
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 64<<10))
	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300:
		return nil
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		return ErrGone
	default:
		return fmt.Errorf("push service answered %d", res.StatusCode)
	}
}

// checkWebTarget rejects subscriptions no message could be sent to.
func checkWebTarget(t Target) error {
	u, err := url.Parse(t.Endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return ErrInvalidSubscription
	}
	key, err := decodeKey(t.P256dh)
	if err != nil {
		return ErrInvalidSubscription
	}
	if _, err := ecdh.P256().NewPublicKey(key); err != nil {
		return ErrInvalidSubscription
	}
	if auth, err := decodeKey(t.Auth); err != nil || len(auth) != 16 {
		return ErrInvalidSubscription
	}
	return nil
}

func decodeKey(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}
