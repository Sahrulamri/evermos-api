package handler

import (
	"net/http"

	"evermos/internal/dto"
	"evermos/internal/service"

	"github.com/labstack/echo/v4"
)

type TrxHandler struct {
	TrxService service.TrxService
}

func NewTrxHandler(s service.TrxService) *TrxHandler {
	return &TrxHandler{TrxService: s}
}

func (h *TrxHandler) Checkout(c echo.Context) error {
	userID := c.Get("user_id").(int64)

	var req dto.CheckoutRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	res, err := h.TrxService.Checkout(userID, req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, res)
}

func (h *TrxHandler) List(c echo.Context) error {
	userID := c.Get("user_id").(int64)

	res, _ := h.TrxService.List(userID)
	return c.JSON(http.StatusOK, res)
}
