package friend

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/schmubble/new/internal/auth"
	"github.com/SoWieMarkus/schmubble/new/internal/platform/httpx"
	"github.com/SoWieMarkus/schmubble/new/internal/user"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Mount registers the routes. All of them need a logged in user.
func (h *Handler) Mount(r chi.Router) {
	r.Route("/friends", func(r chi.Router) {
		r.Get("/", h.overview)
		r.Post("/requests", h.sendRequest)
		r.Post("/requests/{userID}/accept", h.accept)
		r.Delete("/{userID}", h.remove)
	})
}

// overview lists friends with their online status and open requests.
//
//	@Summary	Friends and requests
//	@Tags		friends
//	@Produce	json
//	@Success	200	{object}	OverviewResponse
//	@Router		/friends [get]
func (h *Handler) overview(w http.ResponseWriter, r *http.Request) {
	o, err := h.service.Overview(r.Context(), auth.CurrentUser(r).UserID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toOverviewResponse(o))
}

// sendRequest asks another user to become friends. If they already asked
// you, their request is accepted instead.
//
//	@Summary	Send a friend request
//	@Tags		friends
//	@Accept		json
//	@Produce	json
//	@Param		body	body		SendRequestBody	true	"user to befriend"
//	@Success	200		{object}	SendRequestResponse
//	@Failure	400		{object}	httpx.Problem
//	@Failure	404		{object}	httpx.Problem
//	@Failure	409		{object}	httpx.Problem
//	@Router		/friends/requests [post]
func (h *Handler) sendRequest(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[SendRequestBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	relation, err := h.service.SendRequest(r.Context(), me(r), body.Username)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, SendRequestResponse{Relation: relation})
}

// accept accepts a friend request another user sent you.
//
//	@Summary	Accept a friend request
//	@Tags		friends
//	@Param		userID	path	int	true	"user who sent the request"
//	@Success	204
//	@Failure	404	{object}	httpx.Problem
//	@Router		/friends/requests/{userID}/accept [post]
func (h *Handler) accept(w http.ResponseWriter, r *http.Request) {
	otherID, err := httpx.PathID(r, "userID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := h.service.Accept(r.Context(), me(r), otherID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// remove declines a request, cancels your own request or ends a friendship.
//
//	@Summary	Remove a friend or request
//	@Tags		friends
//	@Param		userID	path	int	true	"other user"
//	@Success	204
//	@Failure	404	{object}	httpx.Problem
//	@Router		/friends/{userID} [delete]
func (h *Handler) remove(w http.ResponseWriter, r *http.Request) {
	otherID, err := httpx.PathID(r, "userID")
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := h.service.Remove(r.Context(), auth.CurrentUser(r).UserID, otherID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

func me(r *http.Request) user.User {
	id := auth.CurrentUser(r)
	return user.User{
		ID:          id.UserID,
		Username:    id.Username,
		DisplayName: id.DisplayName,
		Avatar:      id.Avatar,
		Locale:      id.Locale,
		CreatedAt:   id.CreatedAt,
	}
}
