package shop

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/gokit/httpx"

	shopassets "github.com/SoWieMarkus/schmubble/assets/shop"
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
	r.Get("/shop", h.get)
	r.Post("/shop/unlock", h.unlock)
}

// get returns the coins of the user and every skin and avatar for sale.
//
//	@Summary	Shop
//	@Tags		shop
//	@Produce	json
//	@Success	200	{object}	ShopResponse
//	@Router		/shop [get]
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	s, err := h.service.Get(r.Context(), auth.CurrentUser(r).UserID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toShopResponse(s))
}

// unlock buys a skin or an avatar with coins.
//
//	@Summary	Unlock item
//	@Tags		shop
//	@Accept		json
//	@Produce	json
//	@Param		body	body		UnlockBody	true	"item"
//	@Success	200		{object}	ShopResponse
//	@Failure	400		{object}	httpx.Problem
//	@Failure	404		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Failure	422		{object}	httpx.Problem
//	@Router		/shop/unlock [post]
func (h *Handler) unlock(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[UnlockBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	s, err := h.service.Unlock(r.Context(), auth.CurrentUser(r).UserID, shopassets.Kind(body.Kind), body.Name)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toShopResponse(s))
}
