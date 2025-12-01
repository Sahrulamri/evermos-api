package handler

import (
	"net/http"

	"evermos/internal/dto"
	"evermos/internal/service"

	"github.com/labstack/echo/v4"
)

type ProdukHandler struct {
	ProdukService service.ProdukService
}

func NewProdukHandler(s service.ProdukService) *ProdukHandler {
	return &ProdukHandler{ProdukService: s}
}

func (h *ProdukHandler) Create(c echo.Context) error {
	userID := c.Get("user_id").(int64)

	var req dto.ProdukRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	res, err := h.ProdukService.Create(userID, req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, res)
}

func (h *ProdukHandler) List(c echo.Context) error {
	q := c.QueryParam("q")
	category := c.QueryParam("category")
	page := c.QueryParam("page")

	res, _ := h.ProdukService.List(q, category, page)
	return c.JSON(http.StatusOK, res)
}
