package handler

import (
	"net/http"

	"evermos/internal/dto"
	"evermos/internal/service"

	"github.com/labstack/echo/v4"
)

type CategoryHandler struct {
	CategoryService service.CategoryService
}

func NewCategoryHandler(s service.CategoryService) *CategoryHandler {
	return &CategoryHandler{CategoryService: s}
}

func (h *CategoryHandler) Create(c echo.Context) error {
	var req dto.CategoryRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, err)
	}

	res, err := h.CategoryService.Create(req)
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, res)
}

func (h *CategoryHandler) List(c echo.Context) error {
	res, _ := h.CategoryService.List()
	return c.JSON(http.StatusOK, res)
}
