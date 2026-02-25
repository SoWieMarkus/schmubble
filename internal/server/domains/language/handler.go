package language

import (
	"github.com/SoWieMarkus/schmubble/pkg/language"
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
	group := router.Group("/language")
	group.GET("/flag/:language", h.GetFlag)
}

func (h *Handler) GetFlag(c *echo.Context) error {
	languageCode := c.Param("language")
	if languageCode == "" {
		return echo.ErrBadRequest
	}

	flag, err := h.service.GetFlag(language.Code(languageCode))
	if err != nil {
		return err
	}
	return c.Blob(200, "image/jpg", flag)
}
