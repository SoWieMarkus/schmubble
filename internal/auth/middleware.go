package auth

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/platform/httpx"
)

type contextKey struct{}

var identityKey contextKey

// CurrentUser returns the logged in user. Only call it behind RequireUser.
func CurrentUser(r *http.Request) Identity {
	id, _ := r.Context().Value(identityKey).(Identity)
	return id
}

// WithIdentity stores id in ctx. Exposed for handler tests of other packages.
func WithIdentity(ctx context.Context, id Identity) context.Context {
	return context.WithValue(ctx, identityKey, id)
}

// RequireUser resolves the session and rejects anonymous requests. Apps send
// the session token as "Authorization: Bearer <token>", the website keeps it
// in a cookie. Only cookie sessions get cookies back.
func (h *Handler) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, bearer := h.sessionToken(r)
		if token == "" {
			httpx.Error(w, r, domain.ErrUnauthenticated)
			return
		}
		identity, extended, err := h.service.Authenticate(r.Context(), token)
		if errors.Is(err, domain.ErrUnauthenticated) && !bearer {
			h.clearSessionCookie(w)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		if !extended.IsZero() && !bearer {
			h.setSessionCookie(w, token, extended)
		}
		next.ServeHTTP(w, r.WithContext(WithIdentity(r.Context(), identity)))
	})
}

// sessionToken returns the session token of r: from the Authorization
// header (bearer is true) or else from the session cookie.
func (h *Handler) sessionToken(r *http.Request) (token string, bearer bool) {
	if header := r.Header.Get("Authorization"); header != "" {
		scheme, value, ok := strings.Cut(header, " ")
		if ok && strings.EqualFold(scheme, "Bearer") {
			return strings.TrimSpace(value), true
		}
		return "", true
	}
	if cookie, err := r.Cookie(h.cookieName()); err == nil {
		return cookie.Value, false
	}
	return "", false
}
