package avatar

import (
	_ "embed"
	"net/http"

	"github.com/labstack/echo/v4"
)

type Handler struct {
	avatars map[string][]byte
}

func NewHandler(avatars map[string][]byte) *Handler {
	return &Handler{
		avatars: avatars,
	}
}

func (h *Handler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/avatar")
	group.GET("/:name", h.getAvatar)
	group.GET("/available", h.getAvailableAvatars)
}

// Handles getting user avatar endpoint
func (h *Handler) getAvatar(c echo.Context) error {
	avatarName := c.Param("name")
	avatar, ok := h.avatars[avatarName]
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "Avatar not found")
	}
	return c.Blob(http.StatusOK, "image/jpeg", avatar)
}

func (h *Handler) getAvailableAvatars(c echo.Context) error {
	avatarNames := make([]string, 0, len(h.avatars))
	for name := range h.avatars {
		avatarNames = append(avatarNames, name)
	}
	return c.JSON(http.StatusOK, avatarNames)
}
