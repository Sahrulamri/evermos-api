package handler

import (
	"net/http"

	"evermos/internal/dto"
	"evermos/internal/service"

	"github.com/labstack/echo/v4"
)

type AlamatHandler struct {
	AlamatService service.AlamatService
}

func NewAlamatHandler(s service.AlamatService) *AlamatHandler {
	return &AlamatHandler{AlamatService: s}
}

func (h *AlamatHandler) Create(c echo.Context) error {
	userID := c.Get("user_id").(int64)

	var req dto.AlamatRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, h.AlamatService.Create(userID, req))
}

func (h *AlamatHandler) List(c echo.Context) error {
	userID := c.Get("user_id").(int64)

	return c.JSON(http.StatusOK, h.AlamatService.List(userID))
}

func (h *AlamatHandler) Update(c echo.Context) error {
	userID := c.Get("user_id").(int64)
	id := c.Param("id")

	var req dto.AlamatRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	return c.JSON(http.StatusOK, h.AlamatService.Update(userID, id, req))
}

func (h *AlamatHandler) Delete(c echo.Context) error {
	userID := c.Get("user_id").(int64)
	id := c.Param("id")

	if err := h.AlamatService.Delete(userID, id); err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, echo.Map{"message": "alamat deleted"})
}
