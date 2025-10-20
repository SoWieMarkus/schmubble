package handler

import (
	_ "embed"
	"net/http"

	"github.com/labstack/echo/v4"
)

type AvatarHandler struct {
	avatars map[string][]byte
}

func NewAvatarHandler(avatars map[string][]byte) *AvatarHandler {
	return &AvatarHandler{
		avatars: avatars,
	}
}

func (h *AvatarHandler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/avatar")
	group.GET("/:name", h.getAvatar)
	group.GET("/available", h.getAvailableAvatars)
}

// Handles getting user avatar endpoint
func (h *AvatarHandler) getAvatar(c echo.Context) error {
	avatarName := c.Param("name")
	avatar, ok := h.avatars[avatarName]
	if !ok {
		return echo.NewHTTPError(http.StatusNotFound, "Avatar not found")
	}
	return c.Blob(http.StatusOK, "image/jpeg", avatar)
}

func (h *AvatarHandler) getAvailableAvatars(c echo.Context) error {
	avatarNames := make([]string, 0, len(h.avatars))
	for name := range h.avatars {
		avatarNames = append(avatarNames, name)
	}
	return c.JSON(http.StatusOK, avatarNames)
}
