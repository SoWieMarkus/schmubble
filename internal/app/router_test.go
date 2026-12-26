package app

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/SoWieMarkus/schmubble/internal/platform/metrics"
	"github.com/SoWieMarkus/schmubble/internal/platform/store/storetest"
)

const testOrigin = "http://localhost:5173"

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newTestServerWith(t, nil)
}

// newTestServerWith lets configure change the configuration first.
func newTestServerWith(t *testing.T, configure func(*Config)) *httptest.Server {
	t.Helper()
	publicURL, _ := url.Parse(testOrigin)
	cfg := Config{
		PublicURL:                   publicURL,
		PasswordRegistrationEnabled: true,
		PasswordLoginEnabled:        true,
		SessionTTL:                  24 * time.Hour,
		DailyDir:                    t.TempDir(),
		DataDir:                     t.TempDir(),
	}
	if configure != nil {
		configure(&cfg)
	}
	c, err := build(cfg, "test", storetest.New(t), metrics.New("test", nil))
	if err != nil {
		t.Fatal(err)
	}
	c.games.SetFirstPlayer(func() uint64 { return 0 }) // the creator moves first
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		_ = c.bots.Run(ctx)
		close(done)
	}()
	srv := httptest.NewServer(c.router)
	t.Cleanup(func() {
		c.hub.CloseAll()
		srv.Close()
		cancel()
		<-done
	})
	return srv
}

// client is a browser-like client with its own cookie jar.
type client struct {
	t    *testing.T
	base string
	http *http.Client
}

func newClient(t *testing.T, srv *httptest.Server) *client {
	jar, _ := cookiejar.New(nil)
	return &client{t: t, base: srv.URL + "/api/v1", http: &http.Client{Jar: jar}}
}

func (c *client) do(method, path, body string, out any) int {
	c.t.Helper()
	req, err := http.NewRequest(method, c.base+path, strings.NewReader(body))
	if err != nil {
		c.t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", testOrigin)
	res, err := c.http.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if out != nil {
		if err := json.NewDecoder(res.Body).Decode(out); err != nil {
			c.t.Fatalf("%s %s: decode: %v", method, path, err)
		}
	}
	return res.StatusCode
}

func TestAccountAndFriendFlow(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	alice, bob := newClient(t, srv), newClient(t, srv)

	if code := alice.do("GET", "/account", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("anonymous /account: expected 401, got %d", code)
	}

	var me struct {
		ID          int64  `json:"id"`
		DisplayName string `json:"displayName"`
		Locale      string `json:"locale"`
	}
	if code := alice.do("POST", "/auth/register", `{"username":"alice","password":"correct horse","locale":"de"}`, &me); code != http.StatusCreated {
		t.Fatalf("register alice: %d", code)
	}
	if me.DisplayName != "alice" || me.Locale != "de" {
		t.Fatalf("unexpected account %+v", me)
	}
	if code := bob.do("POST", "/auth/register", `{"username":"bob","password":"correct horse"}`, nil); code != http.StatusCreated {
		t.Fatalf("register bob: %d", code)
	}

	var problem struct {
		Code string `json:"code"`
	}
	if code := bob.do("POST", "/auth/register", `{"username":"ALICE","password":"correct horse"}`, &problem); code != http.StatusConflict || problem.Code != "username_taken" {
		t.Fatalf("duplicate username: %d %s", code, problem.Code)
	}

	if code := alice.do("POST", "/friends/requests", `{"username":"bob"}`, nil); code != http.StatusOK {
		t.Fatalf("friend request: %d", code)
	}
	var profile struct {
		Relation string `json:"relation"`
	}
	if code := bob.do("GET", "/users/alice", "", &profile); code != http.StatusOK || profile.Relation != "incoming" {
		t.Fatalf("bob sees alice: %d %s", code, profile.Relation)
	}
	if code := bob.do("POST", "/friends/requests/"+itoa(me.ID)+"/accept", "", nil); code != http.StatusNoContent {
		t.Fatalf("accept: %d", code)
	}

	var overview struct {
		Friends []struct {
			User struct {
				Username string `json:"username"`
			} `json:"user"`
		} `json:"friends"`
		Incoming []any `json:"incoming"`
		Outgoing []any `json:"outgoing"`
	}
	if code := alice.do("GET", "/friends", "", &overview); code != http.StatusOK {
		t.Fatalf("overview: %d", code)
	}
	if len(overview.Friends) != 1 || overview.Friends[0].User.Username != "bob" || overview.Incoming == nil || overview.Outgoing == nil {
		t.Fatalf("unexpected overview %+v", overview)
	}

	// Avatars other than the default unlock with levels.
	if code := alice.do("PUT", "/account/profile", `{"displayName":"Alice","avatar":"chester","locale":"en"}`, nil); code != http.StatusForbidden {
		t.Fatalf("locked avatar: expected 403, got %d", code)
	}
	if code := alice.do("PUT", "/account/profile", `{"displayName":"Alice","avatar":"default","locale":"en"}`, &me); code != http.StatusOK || me.DisplayName != "Alice" {
		t.Fatalf("update profile: %d %+v", code, me)
	}

	if code := alice.do("POST", "/auth/logout", "", nil); code != http.StatusNoContent {
		t.Fatalf("logout: %d", code)
	}
	if code := alice.do("GET", "/account", "", nil); code != http.StatusUnauthorized {
		t.Fatalf("after logout: expected 401, got %d", code)
	}
}

func TestCrossOriginRequestsAreRejected(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	req, _ := http.NewRequest("POST", srv.URL+"/api/v1/auth/register", strings.NewReader(`{"username":"eve","password":"correct horse"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", res.StatusCode)
	}
}

func TestPublicMetaRoutes(t *testing.T) {
	t.Parallel()
	srv := newTestServer(t)
	c := newClient(t, srv)

	var langs struct {
		Items []struct {
			Code         string         `json:"code"`
			Alphabet     []string       `json:"alphabet"`
			LetterScores map[string]int `json:"letterScores"`
		} `json:"items"`
	}
	if code := c.do("GET", "/languages", "", &langs); code != http.StatusOK {
		t.Fatalf("languages: %d", code)
	}
	if len(langs.Items) != 2 || langs.Items[0].Code != "de" || langs.Items[0].LetterScores["Ä"] != 6 {
		t.Fatalf("unexpected languages %+v", langs.Items)
	}

	res, err := http.Get(srv.URL + "/api/v1/avatars/chester")
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "image/jpeg" {
		t.Fatalf("avatar: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	if code := c.do("GET", "/avatars/..%2Fsecret", "", nil); code != http.StatusNotFound {
		t.Fatalf("unknown avatar: expected 404, got %d", code)
	}
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}
