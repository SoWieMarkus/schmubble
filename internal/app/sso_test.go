package app

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/SoWieMarkus/gokit/oidc/oidctest"
)

// ssoBrowser plays the website and the browser against the real router.
type ssoBrowser struct {
	t    *testing.T
	base string
	http *http.Client
}

func newSSOServer(t *testing.T, p *oidctest.Provider) *httptest.Server {
	t.Helper()
	return newTestServerWith(t, func(cfg *Config) {
		cfg.OIDCIssuer = p.Issuer
		cfg.OIDCClientID = "app"
		cfg.OIDCClientSecret = "secret"
		cfg.OIDCName = "Test"
	})
}

func newSSOBrowser(t *testing.T, srv *httptest.Server) *ssoBrowser {
	t.Helper()
	jar, _ := cookiejar.New(nil)
	return &ssoBrowser{t: t, base: srv.URL, http: &http.Client{
		Jar:           jar,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// reply is a response whose body has been read.
type reply struct {
	status   int
	location string
	body     []byte
}

func (b *ssoBrowser) do(method, target, body string) reply {
	b.t.Helper()
	req, err := http.NewRequestWithContext(b.t.Context(), method, target, strings.NewReader(body))
	if err != nil {
		b.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := b.http.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	return reply{status: res.StatusCode, location: res.Header.Get("Location"), body: raw}
}

// sso goes through the provider and returns the page the user ends up on.
func (b *ssoBrowser) sso(startPath string) string {
	b.t.Helper()
	res := b.do(http.MethodPost, b.base+startPath, `{"returnTo":"/page"}`)
	if res.status != http.StatusOK {
		b.t.Fatalf("start: status %d", res.status)
	}
	var start struct{ URL string }
	if err := json.Unmarshal(res.body, &start); err != nil {
		b.t.Fatal(err)
	}
	return b.visit(start.URL)
}

// visit logs in at the provider and returns where the callback leads to.
func (b *ssoBrowser) visit(provider string) string {
	b.t.Helper()
	back, err := url.Parse(b.do(http.MethodGet, provider, "").location)
	if err != nil {
		b.t.Fatal(err)
	}
	if want := "http://localhost:5173/api/v1/auth/sso/callback"; !strings.HasPrefix(back.String(), want) {
		b.t.Fatalf("redirect url %s, want %s", back, want)
	}
	res := b.do(http.MethodGet, b.base+back.RequestURI(), "")
	if res.status != http.StatusSeeOther {
		b.t.Fatalf("callback: status %d", res.status)
	}
	return res.location
}

func (b *ssoBrowser) status(method, path, body string) int {
	b.t.Helper()
	return b.do(method, b.base+"/api/v1"+path, body).status
}

func TestSSOLoginAndLink(t *testing.T) {
	t.Parallel()
	p := oidctest.Start(t, "app", "secret")
	b := newSSOBrowser(t, newSSOServer(t, p))
	const login, link = "/api/v1/auth/sso", "/api/v1/account/sso"

	// A new user gets an account and a session.
	if got := b.sso(login); got != "/page" {
		t.Fatalf("login ended on %s", got)
	}
	if got := b.status(http.MethodGet, "/account", ""); got != http.StatusOK {
		t.Fatalf("not logged in: %d", got)
	}
	if got := b.status(http.MethodDelete, "/account/sso", ""); got != http.StatusConflict {
		t.Fatalf("removed the only login: %d", got)
	}
	b.status(http.MethodPost, "/auth/logout", "")

	// An existing account has to be linked by its owner first.
	if got := b.status(http.MethodPost, "/auth/register", `{"username":"markus","password":"correct horse"}`); got != http.StatusCreated {
		t.Fatalf("register: %d", got)
	}
	if got := b.sso(link); got != "/page?ssoError=sso_already_linked" {
		t.Fatalf("linked a login of somebody else: %s", got)
	}
	p.SetUser("markus")
	if got := b.sso(link); got != "/page" {
		t.Fatalf("link ended on %s", got)
	}
	b.status(http.MethodPost, "/auth/logout", "")
	if got := b.status(http.MethodPost, "/account/sso", `{"returnTo":"/"}`); got != http.StatusUnauthorized {
		t.Fatalf("link without a session: %d", got)
	}
	if got := b.sso(login); got != "/page" {
		t.Fatalf("linked login ended on %s", got)
	}

	// A callback nobody asked for changes nothing.
	if got := b.do(http.MethodGet, b.base+"/api/v1/auth/sso/callback?code=x&state=y", "").location; got != "/login?ssoError=sso_expired" {
		t.Fatalf("unexpected callback ended on %s", got)
	}
}

func TestAppSSO(t *testing.T) {
	t.Parallel()
	p := oidctest.Start(t, "app", "secret")
	srv := newSSOServer(t, p)
	b := newSSOBrowser(t, srv)
	app := newAppClient(t, srv)
	verifier := strings.Repeat("v", 43)
	sum := sha256.Sum256([]byte(verifier))
	start := srv.URL + "/api/v1/auth/sso/app?locale=de&challenge=" + base64.RawURLEncoding.EncodeToString(sum[:])
	const appURL = "sowiemark.us.schmubble:/sso?"

	login := b.do(http.MethodGet, start, "")
	if login.status != http.StatusSeeOther {
		t.Fatalf("start: status %d", login.status)
	}
	query, ok := strings.CutPrefix(b.visit(login.location), appURL+"code=")
	if !ok {
		t.Fatalf("did not return to the app: %s", query)
	}
	// Only the app gets a session, not the browser.
	if got := b.status(http.MethodGet, "/account", ""); got != http.StatusUnauthorized {
		t.Fatalf("the browser is logged in: %d", got)
	}
	body := `{"code":"` + query + `","verifier":"` + verifier + `"}`
	var issued struct {
		Token string
		User  struct{ Username, Locale string }
	}
	if got := app.do(http.MethodPost, "/auth/token/sso", body, &issued); got != http.StatusOK {
		t.Fatalf("token: status %d", got)
	}
	if issued.User.Username != "anna" || issued.User.Locale != "de" {
		t.Fatalf("unexpected user %+v", issued.User)
	}
	if got := app.do(http.MethodPost, "/auth/token/sso", body, nil); got != http.StatusBadRequest {
		t.Fatalf("code worked twice: %d", got)
	}
	app.token = issued.Token
	if got := app.do(http.MethodGet, "/account", "", nil); got != http.StatusOK {
		t.Fatalf("token does not work: %d", got)
	}

	// Failures lead back to the app too.
	login = b.do(http.MethodGet, start, "")
	provider, err := url.Parse(login.location)
	if err != nil {
		t.Fatal(err)
	}
	denied := srv.URL + "/api/v1/auth/sso/callback?error=access_denied&state=" + provider.Query().Get("state")
	if got := b.do(http.MethodGet, denied, "").location; got != appURL+"error=sso_denied" {
		t.Fatalf("denied login ended on %s", got)
	}
	if got := b.do(http.MethodGet, srv.URL+"/api/v1/auth/sso/app?challenge=short", "").status; got != http.StatusBadRequest {
		t.Fatalf("bad challenge: status %d", got)
	}
	plain := newTestServer(t)
	res := b.do(http.MethodGet, strings.Replace(start, srv.URL, plain.URL, 1), "")
	if res.location != appURL+"error=sso_disabled" {
		t.Fatalf("server without a provider: %d %s", res.status, res.location)
	}
}

func TestAppSSOLink(t *testing.T) {
	t.Parallel()
	p := oidctest.Start(t, "app", "secret")
	srv := newSSOServer(t, p)
	verifier := strings.Repeat("v", 43)
	sum := sha256.Sum256([]byte(verifier))
	// code goes through the provider in the browser, like the app does.
	code := func() string {
		b := newSSOBrowser(t, srv)
		start := srv.URL + "/api/v1/auth/sso/app?challenge=" + base64.RawURLEncoding.EncodeToString(sum[:])
		back := b.visit(b.do(http.MethodGet, start, "").location)
		code, ok := strings.CutPrefix(back, "sowiemark.us.schmubble:/sso?code=")
		if !ok {
			t.Fatalf("did not return to the app: %s", back)
		}
		return `{"code":"` + code + `","verifier":"` + verifier + `"}`
	}
	register := func(name string) *appClient {
		app := newAppClient(t, srv)
		var issued struct{ Token string }
		if got := app.do(http.MethodPost, "/auth/token/register", `{"username":"`+name+`","password":"correct horse"}`, &issued); got != http.StatusCreated {
			t.Fatalf("register %s: status %d", name, got)
		}
		app.token = issued.Token
		return app
	}
	linked := func(app *appClient) bool {
		var methods struct{ Password, SSO bool }
		if got := app.do(http.MethodGet, "/account/sign-in-methods", "", &methods); got != http.StatusOK {
			t.Fatalf("sign-in methods: status %d", got)
		}
		return methods.SSO
	}

	markus, berta := register("markus"), register("berta")
	if got := newAppClient(t, srv).do(http.MethodPost, "/account/sso/app", code(), nil); got != http.StatusUnauthorized {
		t.Fatalf("link without a session: status %d", got)
	}
	body := code()
	if got := markus.do(http.MethodPost, "/account/sso/app", strings.Replace(body, "vvv", "xxx", 1), nil); got != http.StatusBadRequest || linked(markus) {
		t.Fatalf("link with a wrong verifier: status %d", got)
	}
	body = code()
	if got := markus.do(http.MethodPost, "/account/sso/app", body, nil); got != http.StatusNoContent || !linked(markus) {
		t.Fatalf("link: status %d", got)
	}
	if got := markus.do(http.MethodPost, "/account/sso/app", body, nil); got != http.StatusBadRequest {
		t.Fatalf("code worked twice: status %d", got)
	}
	if got := berta.do(http.MethodPost, "/account/sso/app", code(), nil); got != http.StatusConflict || linked(berta) {
		t.Fatalf("linked a login of somebody else: status %d", got)
	}

	// The provider logs into the linked account now, until it is unlinked.
	var issued struct{ User struct{ Username string } }
	if got := newAppClient(t, srv).do(http.MethodPost, "/auth/token/sso", code(), &issued); got != http.StatusOK || issued.User.Username != "markus" {
		t.Fatalf("login: status %d as %q", got, issued.User.Username)
	}
	if got := markus.do(http.MethodDelete, "/account/sso", "", nil); got != http.StatusNoContent || linked(markus) {
		t.Fatalf("unlink: status %d", got)
	}
}

func TestPasswordsOffForApps(t *testing.T) {
	t.Parallel()
	srv := newTestServerWith(t, func(cfg *Config) {
		cfg.PasswordRegistrationEnabled = false
		cfg.PasswordLoginEnabled = false
	})
	app := newAppClient(t, srv)
	for _, path := range []string{"/auth/token", "/auth/token/register", "/auth/login", "/auth/register"} {
		if got := app.do(http.MethodPost, path, `{"username":"anna","password":"correct horse"}`, nil); got != http.StatusForbidden {
			t.Errorf("%s: status %d", path, got)
		}
	}
}
