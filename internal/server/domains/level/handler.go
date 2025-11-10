package level

import (
	"net/http"
	"strconv"

	"github.com/SoWieMarkus/schmubble/internal/server/middleware"
	"github.com/SoWieMarkus/schmubble/pkg/language"
	"github.com/labstack/echo/v4"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/level")
	group.GET("/:language", h.GetAllLevels)
	group.GET("/:language/:levelNumber", h.GetLevel)
}

// TODO: Test me
func (h *Handler) GetAllLevels(c echo.Context) error {
	languageCode := c.Param("language")
	if languageCode == "" {
		return echo.ErrBadRequest
	}

	userID, err := middleware.GetAuthenticatedUser(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	levels, err := h.service.levels.GetAllResultsByUserID(userID, language.Code(languageCode))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, levels)
}

func (h *Handler) GetLevel(c echo.Context) error {
	languageCode := c.Param("language")
	if languageCode == "" {
		return echo.ErrBadRequest
	}

	levelNumber := c.Param("levelNumber")
	if levelNumber == "" {
		return echo.ErrBadRequest
	}

	// levelNumber param parsing left as an exercise to the reader
	levelNumberInt, err := strconv.Atoi(levelNumber)
	if err != nil {
		return echo.ErrBadRequest
	}

	userID, err := middleware.GetAuthenticatedUser(c)
	if err != nil {
		return echo.ErrUnauthorized
	}

	level, err := h.service.GetLevel(userID, levelNumberInt, language.Code(languageCode))
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, level)
}
