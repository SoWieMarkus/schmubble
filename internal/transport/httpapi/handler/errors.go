package handler

import (
	"errors"
	"net/http"

	"github.com/SoWieMarkus/schmubble/internal/domain"
	"github.com/SoWieMarkus/schmubble/internal/domain/game"
	"github.com/SoWieMarkus/schmubble/internal/transport/httpx"
)

// writeDomainError maps domain sentinel errors to HTTP responses.
func writeDomainError(w http.ResponseWriter, err error) {
	// Engine rule violations carry a user-facing message explaining why a move
	// was rejected; surface it directly with a 400.
	var engineErr *game.EngineError
	if errors.As(err, &engineErr) {
		httpx.Error(w, http.StatusBadRequest, engineErr.Error())
		return
	}
	switch {
	case errors.Is(err, domain.ErrNotFound):
		httpx.Error(w, http.StatusNotFound, "not found")
	case errors.Is(err, domain.ErrConflict):
		httpx.Error(w, http.StatusConflict, "already exists")
	case errors.Is(err, domain.ErrUnauthorized):
		httpx.Error(w, http.StatusUnauthorized, "invalid credentials")
	case errors.Is(err, domain.ErrForbidden):
		httpx.Error(w, http.StatusForbidden, "forbidden")
	case errors.Is(err, domain.ErrInvalidInput):
		httpx.Error(w, http.StatusBadRequest, "invalid input")
	default:
		httpx.Error(w, http.StatusInternalServerError, "internal server error")
	}
}
