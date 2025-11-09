package profile

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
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
	group := router.Group("/profile")
	group.GET("/:userID", h.getProfile)
	group.GET("/search", h.getProfilesByUsername)
}

func (h *Handler) getProfile(c echo.Context) error {
	userID, err := strconv.ParseInt(c.Param("userID"), 10, 64)
	if err != nil || userID == 0 {
		return echo.ErrBadRequest
	}
	profile, err := h.service.GetProfile(userID)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, profile)
}

func (h *Handler) getProfilesByUsername(c echo.Context) error {
	username := c.QueryParam("name")
	if len(username) < 3 {
		return echo.ErrBadRequest
	}
	profiles, err := h.service.GetProfilesByName(username)
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, profiles)
}
