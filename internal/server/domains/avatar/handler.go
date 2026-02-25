package avatar

import (
	_ "embed"
	"net/http"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/avatar")
	group.GET("/:name", h.getAvatar)
	group.GET("", h.getAvailableAvatars)
}

func (h *Handler) getAvatar(c *echo.Context) error {
	avatarName := c.Param("name")
	avatar, err := h.service.GetAvatar(avatarName)
	if err != nil {
		return err
	}
	if avatar == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Avatar not found")
	}
	return c.Blob(http.StatusOK, "image/jpeg", avatar)
}

func (h *Handler) getAvailableAvatars(c *echo.Context) error {
	avatarNames := h.service.GetAvailableAvatars()
	return c.JSON(http.StatusOK, avatarNames)
}
