package push

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/SoWieMarkus/gokit/httpx"

	"github.com/SoWieMarkus/schmubble/internal/auth"
)

type Handler struct {
	service      *Service
	webPublicKey string
}

func NewHandler(service *Service, webPublicKey string) *Handler {
	return &Handler{service: service, webPublicKey: webPublicKey}
}

// Mount registers the routes. All of them need a logged in user.
func (h *Handler) Mount(r chi.Router) {
	r.Get("/push", h.status)
	r.Put("/push/settings", h.saveSettings)
	r.Put("/push/subscription", h.subscribe)
	r.Delete("/push/subscription", h.unsubscribe)
}

// status returns the notification settings of the user and what this device
// needs to subscribe.
//
//	@Summary	Notification settings
//	@Tags		push
//	@Produce	json
//	@Success	200	{object}	StatusResponse
//	@Router		/push [get]
func (h *Handler) status(w http.ResponseWriter, r *http.Request) {
	id := auth.CurrentUser(r)
	s, err := h.service.Status(r.Context(), id.UserID, id.SessionID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, toStatusResponse(s, h.webPublicKey))
}

// saveSettings changes what the user is notified about, on all devices.
//
//	@Summary	Change notification settings
//	@Tags		push
//	@Accept		json
//	@Param		body	body	SettingsBody	true	"settings"
//	@Success	204
//	@Failure	400	{object}	httpx.Problem	"invalid_time, invalid_time_zone"
//	@Router		/push/settings [put]
func (h *Handler) saveSettings(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[SettingsBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	userID := auth.CurrentUser(r).UserID
	current, err := h.service.settings(r.Context(), userID)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	settings, err := body.settings(current)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	if err := h.service.SaveSettings(r.Context(), userID, settings); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// subscribe sends notifications to this device from now on. Each session has
// one device, logging out ends its notifications.
//
//	@Summary	Turn on notifications on this device
//	@Tags		push
//	@Accept		json
//	@Param		body	body	SubscriptionBody	true	"device"
//	@Success	204
//	@Failure	400	{object}	httpx.Problem	"invalid_push_subscription, invalid_time_zone"
//	@Failure	409	{object}	httpx.Problem	"push_not_supported"
//	@Router		/push/subscription [put]
func (h *Handler) subscribe(w http.ResponseWriter, r *http.Request) {
	body, err := httpx.Decode[SubscriptionBody](w, r)
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	id := auth.CurrentUser(r)
	err = h.service.Subscribe(r.Context(), id.UserID, id.SessionID, Subscription{
		Kind:     Kind(body.Kind),
		Target:   Target{Endpoint: body.Endpoint, P256dh: body.P256dh, Auth: body.Auth},
		TimeZone: body.TimeZone,
	})
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}

// unsubscribe ends the notifications of this device.
//
//	@Summary	Turn off notifications on this device
//	@Tags		push
//	@Success	204
//	@Router		/push/subscription [delete]
func (h *Handler) unsubscribe(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Unsubscribe(r.Context(), auth.CurrentUser(r).SessionID); err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.NoContent(w)
}
