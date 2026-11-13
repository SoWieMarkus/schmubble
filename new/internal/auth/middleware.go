package auth

import (
	"context"
	"errors"
	"net/http"

	"github.com/SoWieMarkus/schmubble/new/internal/domain"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/httpx"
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

// RequireUser resolves the session cookie and rejects anonymous requests.
func (h *Handler) RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(h.cookieName())
		if err != nil {
			httpx.Error(w, r, domain.ErrUnauthenticated)
			return
		}
		identity, extended, err := h.service.Authenticate(r.Context(), cookie.Value)
		if errors.Is(err, domain.ErrUnauthenticated) {
			h.clearSessionCookie(w)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		if !extended.IsZero() {
			h.setSessionCookie(w, cookie.Value, extended)
		}
		next.ServeHTTP(w, r.WithContext(WithIdentity(r.Context(), identity)))
	})
}
