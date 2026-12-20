package auth

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/SoWieMarkus/gokit/apperr"
	"github.com/SoWieMarkus/gokit/httpx"
	"github.com/SoWieMarkus/gokit/oidc"
)

// SSOCallbackPath is where the login provider sends users back to, below the
// API prefix.
const SSOCallbackPath = "/auth/sso/callback"

// ssoErrorParam carries the error code of a failed login to the website.
const ssoErrorParam = "ssoError"

// ssoFlow is remembered in the browser while the user is at the provider.
type ssoFlow struct {
	ReturnTo string `json:"r"`
	// LinkUserID is set when a logged in user connects their account.
	LinkUserID int64 `json:"l,omitempty"`
	// AppChallenge is set when the mobile app logs in, see startAppSSO.
	AppChallenge string `json:"a,omitempty"`
	// Locale is the UI language of a new account.
	Locale string `json:"o,omitempty"`
}

// startSSO begins a login through the provider. The website has to open the
// returned URL.
//
//	@ID			startSSO
//	@Summary	Log in through the login provider
//	@Tags		auth
//	@Accept		json
//	@Produce	json
//	@Param		body	body		SSOStartBody	true	"where to continue"
//	@Success	200		{object}	SSOStartResponse
//	@Failure	404		{object}	httpx.Problem
//	@Failure	502		{object}	httpx.Problem
//	@Router		/auth/sso [post]
func (h *Handler) startSSO(w http.ResponseWriter, r *http.Request) {
	h.beginSSO(w, r, 0)
}

// linkSSO connects the account of the current user with the login provider.
//
//	@ID			linkSSO
//	@Summary	Link the login provider
//	@Tags		account
//	@Accept		json
//	@Produce	json
//	@Param		body	body		SSOStartBody	true	"where to continue"
//	@Success	200		{object}	SSOStartResponse
//	@Failure	404		{object}	httpx.Problem
//	@Failure	502		{object}	httpx.Problem
//	@Router		/account/sso [post]
func (h *Handler) linkSSO(w http.ResponseWriter, r *http.Request) {
	h.beginSSO(w, r, CurrentUser(r).UserID)
}

func (h *Handler) beginSSO(w http.ResponseWriter, r *http.Request, linkUserID int64) {
	body, err := httpx.Decode[SSOStartBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if h.cfg.SSO == nil {
		httpx.Error(w, r, ErrSSODisabled)
		return
	}
	target, err := h.cfg.SSO.Begin(w, r, ssoFlow{ReturnTo: body.ReturnTo, LinkUserID: linkUserID, Locale: body.Locale})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, SSOStartResponse{URL: target})
}

// ssoCallback finishes a login or link. The browser navigates here, so errors
// go to the website, or the app, as a query parameter instead of a problem
// document.
//
//	@ID			finishSSO
//	@Summary	Way back from the login provider
//	@Tags		auth
//	@Success	303
//	@Router		/auth/sso/callback [get]
func (h *Handler) ssoCallback(w http.ResponseWriter, r *http.Request) {
	if h.cfg.SSO == nil {
		httpx.Error(w, r, ErrSSODisabled)
		return
	}
	flow := ssoFlow{ReturnTo: "/login"}
	code, err := h.finishSSO(w, r, &flow)
	if err != nil && apperr.KindOf(err) == 0 {
		httpx.Error(w, r, err)
		return
	}
	target := returnURL(flow.ReturnTo, err)
	if flow.AppChallenge != "" {
		target = appReturnURL(code, err)
	}
	redirectSSO(w, r, target)
}

func redirectSSO(w http.ResponseWriter, r *http.Request, target string) {
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// finishSSO logs the browser in or links the account. Logins of the app get a
// code instead, the browser stays logged out.
func (h *Handler) finishSSO(w http.ResponseWriter, r *http.Request, flow *ssoFlow) (appCode string, err error) {
	claims, err := h.cfg.SSO.Finish(w, r, flow)
	if err != nil {
		return "", err
	}
	ext := ExternalIdentity{Issuer: claims.Issuer, Subject: claims.Subject, Username: claims.Username, Locale: flow.Locale}

	if flow.AppChallenge != "" {
		return h.service.IssueAppCode(ext, flow.AppChallenge), nil
	}

	if flow.LinkUserID != 0 {
		// The session decides whose account is linked, not the flow.
		token, _ := h.sessionToken(r)
		identity, _, err := h.service.Authenticate(r.Context(), token)
		if err != nil {
			return "", err
		}
		if identity.UserID != flow.LinkUserID {
			return "", oidc.ErrExpired
		}
		return "", h.service.LinkSSO(r.Context(), identity.UserID, ext)
	}

	issued, err := h.service.LoginSSO(r.Context(), ext, clientInfo(r))
	if err != nil {
		return "", err
	}
	h.setSessionCookie(w, issued.Token, issued.ExpiresAt)
	return "", nil
}

// unlinkSSO removes the login provider from the account.
//
//	@ID			unlinkSSO
//	@Summary	Unlink the login provider
//	@Tags		account
//	@Success	204
//	@Failure	403	{object}	httpx.Problem
//	@Failure	409	{object}	httpx.Problem
//	@Router		/account/sso [delete]
func (h *Handler) unlinkSSO(w http.ResponseWriter, r *http.Request) {
	if err := h.service.UnlinkSSO(r.Context(), CurrentUser(r).UserID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// signInMethods tells how the current user can log in.
//
//	@ID			getSignInMethods
//	@Summary	Sign-in methods
//	@Tags		account
//	@Produce	json
//	@Success	200	{object}	SignInMethodsResponse
//	@Router		/account/sign-in-methods [get]
func (h *Handler) signInMethods(w http.ResponseWriter, r *http.Request) {
	methods, err := h.service.SignInMethods(r.Context(), CurrentUser(r).UserID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, SignInMethodsResponse(methods))
}

// returnURL is the page on this site a login continues on. Anything that
// could leave the site becomes the start page.
func returnURL(raw string, failure error) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil ||
		!strings.HasPrefix(raw, "/") || strings.HasPrefix(u.Path, "//") || strings.Contains(u.Path, `\`) {
		u = &url.URL{Path: "/"}
	}
	query := u.Query()
	query.Del(ssoErrorParam)
	if problem := ssoProblem(failure); problem != "" {
		query.Set(ssoErrorParam, problem)
	}
	u.RawQuery = query.Encode()
	return u.String()
}

// ssoProblem is the code of a failed login, empty without a failure.
func ssoProblem(failure error) string {
	if problem, ok := errors.AsType[*apperr.Error](failure); ok {
		return problem.Code
	}
	return ""
}
