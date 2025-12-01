package handler

import (
	"net/http"

	"evermos/internal/dto"
	"evermos/internal/service"

	"github.com/labstack/echo/v4"
)

type UserHandler struct {
	UserService service.UserService
}

func NewUserHandler(s service.UserService) *UserHandler {
	return &UserHandler{UserService: s}
}

func (h *UserHandler) GetProfile(c echo.Context) error {
	userID := c.Get("user_id").(int64)

	user, err := h.UserService.GetProfile(userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateProfile(c echo.Context) error {
	userID := c.Get("user_id").(int64)

	var req dto.UpdateUserRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if err := h.UserService.UpdateProfile(userID, req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "profile updated"})
}
