package auth

import (
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httprate"

	"github.com/SoWieMarkus/gokit/httpx"
	"github.com/SoWieMarkus/gokit/oidc"
)

const (
	// The __Host- prefix makes browsers reject the cookie unless it is
	// Secure, has Path=/ and no Domain, so it cannot be set by subdomains.
	secureCookieName = "__Host-schmubble_session"
	devCookieName    = "schmubble_session"
)

type HandlerConfig struct {
	SecureCookies bool
	// LoginRateLimit is the number of login/register attempts per IP and
	// minute. Zero disables the limit (tests).
	LoginRateLimit int
	// SSO is the login provider, nil without one.
	SSO     *oidc.Client
	SSOName string
}

type Handler struct {
	service *Service
	cfg     HandlerConfig
}

func NewHandler(service *Service, cfg HandlerConfig) *Handler {
	return &Handler{service: service, cfg: cfg}
}

// Mount registers the public routes under /auth.
func (h *Handler) Mount(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Get("/config", h.config)
		r.Post("/logout", h.logout)
		r.Get(strings.TrimPrefix(SSOCallbackPath, "/auth"), h.ssoCallback)
		r.Group(func(r chi.Router) {
			if h.cfg.LoginRateLimit > 0 {
				r.Use(httprate.LimitBy(h.cfg.LoginRateLimit, time.Minute, clientIPKey,
					httprate.WithLimitHandler(func(w http.ResponseWriter, r *http.Request) {
						httpx.Error(w, r, ErrTooManyLoginAttempt)
					}),
				))
			}
			r.Post("/login", h.login)
			r.Post("/register", h.register)
			r.Post("/token", h.loginToken)
			r.Post("/token/register", h.registerToken)
			r.Post("/sso", h.startSSO)
			r.Get("/sso/app", h.startAppSSO)
			r.Post("/token/sso", h.loginTokenSSO)
		})
	})
}

// MountProtected registers the routes that need a logged in user.
func (h *Handler) MountProtected(r chi.Router) {
	r.Route("/account", func(r chi.Router) {
		r.Get("/", h.me)
		r.Put("/password", h.changePassword)
		r.Get("/sessions", h.sessions)
		r.Delete("/sessions/{sessionID}", h.revokeSession)
		r.Post("/delete", h.deleteAccount)
		r.Get("/sign-in-methods", h.signInMethods)
		r.Post("/sso", h.linkSSO)
		r.Post("/sso/app", h.linkAppSSO)
		r.Delete("/sso", h.unlinkSSO)
	})
}

// config tells the website which auth features are available.
//
//	@Summary	Auth configuration
//	@Tags		auth
//	@Produce	json
//	@Success	200	{object}	ConfigResponse
//	@Router		/auth/config [get]
func (h *Handler) config(w http.ResponseWriter, _ *http.Request) {
	httpx.JSON(w, http.StatusOK, ConfigResponse{
		PasswordRegistrationEnabled: h.service.PasswordRegistrationEnabled(),
		PasswordLoginEnabled:        h.service.PasswordLoginEnabled(),
		SSOName:                     h.cfg.SSOName,
	})
}

// login checks the credentials and sets the session cookie.
//
//	@Summary	Log in
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		CredentialsBody	true	"credentials"
//	@Success	200		{object}	MeResponse
//	@Failure	400		{object}	httpx.Problem
//	@Failure	401		{object}	httpx.Problem
//	@Failure	403		{object}	httpx.Problem
//	@Failure	429		{object}	httpx.Problem
//	@Router		/auth/login [post]
func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[CredentialsBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	issued, err := h.service.Login(r.Context(), body.Username, body.Password, clientInfo(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.setSessionCookie(w, issued.Token, issued.ExpiresAt)
	httpx.JSON(w, http.StatusOK, ToMeResponse(issued.Identity))
}

// register creates an account and logs it in.
//
//	@Summary	Register
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		RegisterBody	true	"new account"
//	@Success	201		{object}	MeResponse
//	@Failure	400		{object}	httpx.Problem
//	@Failure	403		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Failure	429		{object}	httpx.Problem
//	@Router		/auth/register [post]
func (h *Handler) register(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[RegisterBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	issued, err := h.service.Register(r.Context(), Registration(body), clientInfo(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.setSessionCookie(w, issued.Token, issued.ExpiresAt)
	httpx.JSON(w, http.StatusCreated, ToMeResponse(issued.Identity))
}

// loginToken checks the credentials and returns a session token, for apps
// that cannot keep cookies. Send it as "Authorization: Bearer <token>". The
// session slides like a cookie session and shows up in the session list.
//
//	@Summary	Log in with a token
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		CredentialsBody	true	"credentials"
//	@Success	200		{object}	TokenResponse
//	@Failure	400		{object}	httpx.Problem
//	@Failure	401		{object}	httpx.Problem
//	@Failure	403		{object}	httpx.Problem
//	@Failure	429		{object}	httpx.Problem
//	@Router		/auth/token [post]
func (h *Handler) loginToken(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[CredentialsBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	issued, err := h.service.Login(r.Context(), body.Username, body.Password, clientInfo(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toTokenResponse(issued))
}

// registerToken creates an account and returns a session token, see
// loginToken.
//
//	@Summary	Register with a token
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		RegisterBody	true	"new account"
//	@Success	201		{object}	TokenResponse
//	@Failure	400		{object}	httpx.Problem
//	@Failure	403		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Failure	429		{object}	httpx.Problem
//	@Router		/auth/token/register [post]
func (h *Handler) registerToken(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[RegisterBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	issued, err := h.service.Register(r.Context(), Registration(body), clientInfo(r))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, toTokenResponse(issued))
}

// logout ends the current session. It succeeds without a session too.
//
//	@Summary	Log out
//	@Tags		auth
//	@Success	204
//	@Router		/auth/logout [post]
func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	token, bearer := h.sessionToken(r)
	if token != "" {
		if err := h.service.Logout(r.Context(), token); err != nil {
			httpx.Error(w, r, err)
			return
		}
	}
	if !bearer {
		h.clearSessionCookie(w)
	}
	httpx.NoContent(w)
}

// me returns the logged in user.
//
//	@Summary	Current user
//	@Tags		account
//	@Produce	json
//	@Success	200	{object}	MeResponse
//	@Failure	401	{object}	httpx.Problem
//	@Router		/account [get]
func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	httpx.JSON(w, http.StatusOK, ToMeResponse(CurrentUser(r)))
}

// changePassword replaces the password and logs out all other devices.
//
//	@Summary	Change password
//	@Tags		account
//	@Accept		json
//	@Param		body	body	ChangePasswordBody	true	"passwords"
//	@Success	204
//	@Failure	400	{object}	httpx.Problem
//	@Failure	403	{object}	httpx.Problem
//	@Router		/account/password [put]
func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[ChangePasswordBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := h.service.ChangePassword(r.Context(), CurrentUser(r), body.CurrentPassword, body.NewPassword); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// sessions lists the devices that are logged in.
//
//	@Summary	Active sessions
//	@Tags		account
//	@Produce	json
//	@Success	200	{object}	httpx.ListDoc{items=[]SessionResponse}
//	@Router		/account/sessions [get]
func (h *Handler) sessions(w http.ResponseWriter, r *http.Request) {
	id := CurrentUser(r)
	sessions, err := h.service.Sessions(r.Context(), id.UserID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]SessionResponse, len(sessions))
	for i, s := range sessions {
		items[i] = SessionResponse{
			ID:         s.ID,
			UserAgent:  s.UserAgent,
			IP:         s.IP,
			CreatedAt:  s.CreatedAt,
			LastSeenAt: s.LastSeenAt,
			Current:    s.ID == id.SessionID,
		}
	}
	httpx.JSON(w, http.StatusOK, httpx.List[SessionResponse]{Items: items})
}

// revokeSession logs out one device.
//
//	@Summary	Revoke a session
//	@Tags		account
//	@Param		sessionID	path	int	true	"session id"
//	@Success	204
//	@Failure	404	{object}	httpx.Problem
//	@Router		/account/sessions/{sessionID} [delete]
func (h *Handler) revokeSession(w http.ResponseWriter, r *http.Request) {
	sessionID, err := httpx.PathID(r, "sessionID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	id := CurrentUser(r)
	if err := h.service.RevokeSession(r.Context(), id.UserID, sessionID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	if sessionID == id.SessionID {
		h.clearSessionCookie(w)
	}
	httpx.NoContent(w)
}

// deleteAccount removes the account and all its data.
//
//	@Summary	Delete account
//	@Tags		account
//	@Accept		json
//	@Param		body	body	PasswordBody	true	"current password"
//	@Success	204
//	@Failure	403	{object}	httpx.Problem
//	@Router		/account/delete [post]
func (h *Handler) deleteAccount(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[PasswordBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := h.service.DeleteAccount(r.Context(), CurrentUser(r), body.Password); err != nil {
		httpx.Error(w, r, err)
		return
	}
	h.clearSessionCookie(w)
	httpx.NoContent(w)
}

func (h *Handler) cookieName() string {
	if h.cfg.SecureCookies {
		return secureCookieName
	}
	return devCookieName
}

func (h *Handler) setSessionCookie(w http.ResponseWriter, token string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // Secure follows the PUBLIC_URL scheme, false only for local http dev
		Name:     h.cookieName(),
		Value:    token,
		Path:     "/",
		Expires:  expires,
		MaxAge:   int(time.Until(expires).Seconds()),
		HttpOnly: true,
		Secure:   h.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

func (h *Handler) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{ //nolint:gosec // see setSessionCookie
		Name:     h.cookieName(),
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cfg.SecureCookies,
		SameSite: http.SameSiteLaxMode,
	})
}

// clientIPKey rate limits by RemoteAddr. Behind the website's proxy the
// router replaces RemoteAddr with the real client IP first.
func clientIPKey(r *http.Request) (string, error) {
	return httprate.CanonicalizeIP(clientInfo(r).IP), nil
}

func clientInfo(r *http.Request) ClientInfo {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
	}
	return ClientInfo{UserAgent: r.UserAgent(), IP: ip}
}
