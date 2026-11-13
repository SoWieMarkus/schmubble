package user

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/schmubble/new/internal/auth"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/httpx"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Mount registers the routes. All of them need a logged in user.
func (h *Handler) Mount(r chi.Router) {
	r.Get("/users", h.search)
	r.Get("/users/{username}", h.profile)
	r.Put("/account/profile", h.updateProfile)
}

// search finds users by the start of their username or display name.
//
//	@Summary	Search users
//	@Tags		users
//	@Produce	json
//	@Param		q	query		string	true	"start of username or display name"
//	@Success	200	{object}	httpx.ListDoc{items=[]ProfileResponse}
//	@Router		/users [get]
func (h *Handler) search(w http.ResponseWriter, r *http.Request) {
	profiles, err := h.service.Search(r.Context(), auth.CurrentUser(r).UserID, r.URL.Query().Get("q"))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	items := make([]ProfileResponse, len(profiles))
	for i, p := range profiles {
		items[i] = toProfileResponse(p)
	}
	httpx.JSON(w, http.StatusOK, httpx.List[ProfileResponse]{Items: items})
}

// profile returns the public profile of a user.
//
//	@Summary	User profile
//	@Tags		users
//	@Produce	json
//	@Param		username	path		string	true	"username"
//	@Success	200			{object}	ProfileResponse
//	@Failure	404			{object}	httpx.Problem
//	@Router		/users/{username} [get]
func (h *Handler) profile(w http.ResponseWriter, r *http.Request) {
	p, err := h.service.Profile(r.Context(), auth.CurrentUser(r).UserID, chi.URLParam(r, "username"))
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toProfileResponse(p))
}

// updateProfile changes display name, avatar and UI language.
//
//	@Summary	Update profile
//	@Tags		account
//	@Accept		json
//	@Produce	json
//	@Param		body	body		UpdateProfileBody	true	"profile"
//	@Success	200		{object}	auth.MeResponse
//	@Failure	400		{object}	httpx.Problem
//	@Router		/account/profile [put]
func (h *Handler) updateProfile(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[UpdateProfileBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	id := auth.CurrentUser(r)
	u, err := h.service.UpdateProfile(r.Context(), id.UserID, ProfileChange{
		DisplayName: body.DisplayName,
		Avatar:      body.Avatar,
		Locale:      body.Locale,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	id.DisplayName, id.Avatar, id.Locale = u.DisplayName, u.Avatar, u.Locale
	httpx.JSON(w, http.StatusOK, auth.ToMeResponse(id))
}
