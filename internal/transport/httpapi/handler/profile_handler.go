package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/schmubble/internal/domain/user"
	"github.com/SoWieMarkus/schmubble/internal/transport/httpx"
	appmw "github.com/SoWieMarkus/schmubble/internal/transport/middleware"
)

// ProfileHandler exposes the authenticated user's profile endpoints.
type ProfileHandler struct {
	users *user.Service
}

func NewProfileHandler(users *user.Service) *ProfileHandler {
	return &ProfileHandler{users: users}
}

// Routes returns the profile sub-router. It expects the Authenticator
// middleware to be applied by the caller.
func (h *ProfileHandler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Get("/me", h.getMe)
	r.Put("/me", h.updateMe)
	return r
}

type profileDTO struct {
	UserID      int64  `json:"userId"`
	DisplayName string `json:"displayName"`
	Avatar      string `json:"avatar"`
	Elo         int32  `json:"elo"`
}

type updateProfileRequest struct {
	DisplayName string `json:"displayName" validate:"required,min=1,max=32"`
	Avatar      string `json:"avatar" validate:"max=256"`
}

func toProfileDTO(p user.Profile) profileDTO {
	return profileDTO{
		UserID:      p.UserID,
		DisplayName: p.DisplayName,
		Avatar:      p.Avatar,
		Elo:         p.Elo,
	}
}

func (h *ProfileHandler) getMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	profile, err := h.users.GetProfile(r.Context(), userID)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toProfileDTO(profile))
}

func (h *ProfileHandler) updateMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := appmw.UserIDFromContext(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req updateProfileRequest
	if !httpx.BindJSON(w, r, &req) {
		return
	}
	profile, err := h.users.UpdateProfile(r.Context(), userID, req.DisplayName, req.Avatar)
	if err != nil {
		writeDomainError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toProfileDTO(profile))
}
