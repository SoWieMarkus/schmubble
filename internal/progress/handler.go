package progress

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/schmubble/internal/auth"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Mount registers the routes. All of them need a logged in user.
func (h *Handler) Mount(r chi.Router) {
	r.Get("/progress", h.get)
}

// get returns the XP and level of the user and every unlockable item.
//
//	@Summary	Progress
//	@Tags		progress
//	@Produce	json
//	@Success	200	{object}	ProgressResponse
//	@Router		/progress [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	p, err := h.service.Get(r.Context(), auth.CurrentUser(r).UserID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toProgressResponse(p))
}
