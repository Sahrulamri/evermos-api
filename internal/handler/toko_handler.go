package handler

import (
	"net/http"

	"evermos/internal/dto"
	"evermos/internal/service"

	"github.com/labstack/echo/v4"
)

type TokoHandler struct {
	TokoService service.TokoService
}

func NewTokoHandler(s service.TokoService) *TokoHandler {
	return &TokoHandler{TokoService: s}
}

func (h *TokoHandler) GetMyToko(c echo.Context) error {
	userID := c.Get("user_id").(int64)

	toko, err := h.TokoService.GetMyToko(userID)
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, toko)
}

func (h *TokoHandler) UpdateToko(c echo.Context) error {
	userID := c.Get("user_id").(int64)

	var req dto.UpdateTokoRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	if err := h.TokoService.UpdateToko(userID, req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "toko updated"})
}
