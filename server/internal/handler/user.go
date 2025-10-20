package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/SoWieMarkus/schmubble/server/internal/services"
	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	userService *services.UserService
}

func NewUserHandler(userService *services.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

func (h *UserHandler) RegisterRoutes(router *echo.Group) {
	group := router.Group("/user")
	group.POST("/register", h.Register)
	group.POST("/login", h.Login)
	group.GET("/profile/:id", h.GetPublicUserProfile)
}

// Handles user login endpoint
func (h *UserHandler) Login(c echo.Context) error {
	b, _ := io.ReadAll(c.Request().Body)

	type LoginRequestBody struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	var body LoginRequestBody
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request payload")
	}

	token, err := h.userService.Login(body.Username, body.Password)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	response := map[string]string{
		"token": *token,
	}

	return c.JSON(http.StatusOK, response)
}

// Handles user registration endpoint
func (h *UserHandler) Register(c echo.Context) error {
	b, _ := io.ReadAll(c.Request().Body)

	type RegisterRequestBody struct {
		Username string `json:"username" validate:"required,min=2,max=32"`
		Password string `json:"password" validate:"required,min=8,max=256,password"`
	}

	var body RegisterRequestBody
	if err := json.Unmarshal(b, &body); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request payload")
	}

	if err := c.Validate(&body); err != nil {
		return err
	}

	token, err := h.userService.Register(body.Username, body.Password)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	response := map[string]string{
		"token": *token,
	}

	return c.JSON(http.StatusOK, response)
}

// Handles getting public user profile endpoint
func (h *UserHandler) GetPublicUserProfile(c echo.Context) error {
	userId, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid user ID")
	}

	profile, err := h.userService.GetPublicUserProfile(userId)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, err.Error())
	}

	return c.JSON(http.StatusOK, profile)
}
