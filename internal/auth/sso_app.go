package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"net/url"
	"regexp"
	"sync"
	"time"

	"github.com/SoWieMarkus/gokit/apperr"
	"github.com/SoWieMarkus/gokit/httpx"
)

// Apps log in through the provider in the browser of the device, which cannot
// hand a session to them directly. The browser returns to the app with a short
// lived code instead, see startAppSSO. Other apps could receive that link too,
// so the code only works with the verifier of the app that started the login.

const (
	// appSSOURL opens the mobile app. The scheme is its application id.
	appSSOURL = "sowiemark.us.schmubble:/sso"
	// appCodeTTL is how long the app has to redeem its code.
	appCodeTTL = time.Minute
)

// appChallenge is a SHA-256 hash in unpadded base64url.
var appChallenge = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)

// appLogin is a login that waits for its app.
type appLogin struct {
	ext       ExternalIdentity
	challenge string
	expires   time.Time
}

// appLogins keeps the waiting logins by the hash of their code. They only live
// in memory: after a restart the user logs in again.
type appLogins struct {
	mu      sync.Mutex
	waiting map[[sha256.Size]byte]appLogin
}

func (l *appLogins) add(code string, login appLogin, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.waiting == nil {
		l.waiting = map[[sha256.Size]byte]appLogin{}
	}
	for key, other := range l.waiting {
		if now.After(other.expires) {
			delete(l.waiting, key)
		}
	}
	l.waiting[sha256.Sum256([]byte(code))] = login
}

// take returns the login of code and forgets it, so every code works once.
func (l *appLogins) take(code string) (appLogin, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	key := sha256.Sum256([]byte(code))
	login, ok := l.waiting[key]
	delete(l.waiting, key)
	return login, ok
}

// IssueAppCode returns the code the app of challenge redeems for a session
// with LoginApp, or links its account with, see LinkApp.
func (s *Service) IssueAppCode(ext ExternalIdentity, challenge string) string {
	code := rand.Text()
	now := s.now()
	s.appLogins.add(code, appLogin{ext: ext, challenge: challenge, expires: now.Add(appCodeTTL)}, now)
	return code
}

// LoginApp issues a session for a code of IssueAppCode. The account of a new
// user is only created here.
func (s *Service) LoginApp(ctx context.Context, code, verifier string, client ClientInfo) (Issued, error) {
	ext, err := s.redeemAppCode(code, verifier)
	if err != nil {
		return Issued{}, err
	}
	return s.LoginSSO(ctx, ext, client)
}

// LinkApp links the account of the user with the login behind a code of
// IssueAppCode. The app proves with its session whose account it is, the
// browser does not have to know.
func (s *Service) LinkApp(ctx context.Context, userID int64, code, verifier string) error {
	ext, err := s.redeemAppCode(code, verifier)
	if err != nil {
		return err
	}
	return s.LinkSSO(ctx, userID, ext)
}

func (s *Service) redeemAppCode(code, verifier string) (ExternalIdentity, error) {
	login, ok := s.appLogins.take(code)
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if !ok || s.now().After(login.expires) || subtle.ConstantTimeCompare([]byte(challenge), []byte(login.challenge)) != 1 {
		return ExternalIdentity{}, ErrSSOCodeInvalid
	}
	return login.ext, nil
}

// startAppSSO begins a login of the mobile app. The app opens it in the
// browser, because the way back has to end in the browser that started.
//
//	@ID				startAppSSO
//	@Summary		Log the app in through the login provider
//	@Description	Open it in a browser. It ends on sowiemark.us.schmubble:/sso with a code for POST /auth/token/sso or POST /account/sso/app, or with an error code.
//	@Tags			auth
//	@Param			challenge	query	string	true	"SHA-256 of the verifier, base64url without padding"
//	@Param			locale		query	string	false	"UI language of a new account"	Enums(en, de)
//	@Success		303
//	@Failure		400	{object}	httpx.Problem
//	@Failure		429	{object}	httpx.Problem
//	@Router			/auth/sso/app [get]
func (h *Handler) startAppSSO(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	flow := ssoFlow{AppChallenge: query.Get("challenge")}
	if !appChallenge.MatchString(flow.AppChallenge) {
		httpx.Error(w, r, errInvalidChallenge)
		return
	}
	if locale := query.Get("locale"); locale == "en" || locale == "de" {
		flow.Locale = locale
	}
	if h.cfg.SSO == nil {
		redirectSSO(w, r, appReturnURL("", ErrSSODisabled))
		return
	}
	target, err := h.cfg.SSO.Begin(w, r, flow)
	if err != nil {
		if apperr.KindOf(err) == 0 {
			httpx.Error(w, r, err)
			return
		}
		target = appReturnURL("", err)
	}
	redirectSSO(w, r, target)
}

// loginTokenSSO returns a session token for the code of a login through the
// provider, see loginToken.
//
//	@ID			loginTokenSSO
//	@Summary	Log in with a code of the login provider
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		SSOTokenBody	true	"code and verifier"
//	@Success	200		{object}	TokenResponse
//	@Failure	400		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Failure	429		{object}	httpx.Problem
//	@Router		/auth/token/sso [post]
func (h *Handler) loginTokenSSO(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[SSOTokenBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	issued, err := h.service.LoginApp(r.Context(), body.Code, body.Verifier, clientInfo(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toTokenResponse(issued))
}

// linkAppSSO connects the account of the app with the login provider.
//
//	@ID			linkAppSSO
//	@Summary	Link the login provider with a code of the app
//	@Tags		account
//	@Accept		json
//	@Param		body	body	SSOTokenBody	true	"code and verifier"
//	@Success	204
//	@Failure	400	{object}	httpx.Problem
//	@Failure	409	{object}	httpx.Problem
//	@Router		/account/sso/app [post]
func (h *Handler) linkAppSSO(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[SSOTokenBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := h.service.LinkApp(r.Context(), CurrentUser(r).UserID, body.Code, body.Verifier); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// appReturnURL opens the app with the code, or with why the login failed.
func appReturnURL(code string, failure error) string {
	query := url.Values{}
	if problem := ssoProblem(failure); problem != "" {
		query.Set("error", problem)
	} else {
		query.Set("code", code)
	}
	return appSSOURL + "?" + query.Encode()
}
