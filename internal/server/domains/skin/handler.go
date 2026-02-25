package skin

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/skin")
	group.GET("/:name", h.getSkin)
	group.GET("", h.getAvailableSkins)
}

func (h *Handler) getSkin(c *echo.Context) error {
	skinName := c.Param("name")
	skin, err := h.service.GetSkin(skinName)
	if err != nil {
		return err
	}
	return c.Blob(http.StatusOK, "image/png", skin)
}

func (h *Handler) getAvailableSkins(c *echo.Context) error {
	skinNames := h.service.GetAvailableSkins()
	return c.JSON(http.StatusOK, skinNames)
}
