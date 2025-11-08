package avatar

import (
	_ "embed"
	"net/http"

	avatarRepository "github.com/SoWieMarkus/schmubble/internal/server/domains/avatar/repository"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	avatars avatarRepository.Repository
}

func NewHandler(avatars avatarRepository.Repository) *Handler {
	return &Handler{
		avatars: avatars,
	}
}

func (h *Handler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/avatar")
	group.GET("/:name", h.getAvatar)
	group.GET("/available", h.getAvailableAvatars)
}

func (h *Handler) getAvatar(c echo.Context) error {
	avatarName := c.Param("name")
	avatar, err := h.avatars.GetAvatar(avatarName)
	if err != nil {
		return err
	}
	if avatar == nil {
		return echo.NewHTTPError(http.StatusNotFound, "Avatar not found")
	}
	return c.Blob(http.StatusOK, "image/jpeg", avatar)
}

func (h *Handler) getAvailableAvatars(c echo.Context) error {
	avatarNames := h.avatars.GetAvailableAvatars()
	return c.JSON(http.StatusOK, avatarNames)
}
