package skin

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/schmubble/internal/auth"
	"github.com/SoWieMarkus/schmubble/internal/platform/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Mount registers the routes. All of them need a logged in user.
func (h *Handler) Mount(r chi.Router) {
	r.Get("/account/skins", h.list)
	r.Put("/account/skin", h.selectSkin)
}

// list returns all tile skins and which of them the user has unlocked.
//
//	@Summary	Skins
//	@Tags		account
//	@Produce	json
//	@Success	200	{object}	httpx.ListDoc{items=[]SkinResponse}
//	@Router		/account/skins [get]
func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	list, err := h.service.List(r.Context(), auth.CurrentUser(r).UserID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]SkinResponse, len(list))
	for i, s := range list {
		items[i] = SkinResponse{Name: s.Name, Unlocked: s.Unlocked}
	}
	httpx.JSON(w, http.StatusOK, httpx.List[SkinResponse]{Items: items})
}

// selectSkin changes the skin on the back of the user's tiles.
//
//	@Summary	Select skin
//	@Tags		account
//	@Accept		json
//	@Produce	json
//	@Param		body	body		SelectSkinBody	true	"skin"
//	@Success	200		{object}	auth.MeResponse
//	@Failure	400		{object}	httpx.Problem
//	@Failure	403		{object}	httpx.Problem
//	@Router		/account/skin [put]
func (h *Handler) selectSkin(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[SelectSkinBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	id := auth.CurrentUser(r)
	u, err := h.service.Select(r.Context(), id.UserID, body.Skin)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	id.Skin = u.Skin
	httpx.JSON(w, http.StatusOK, auth.ToMeResponse(id))
}
