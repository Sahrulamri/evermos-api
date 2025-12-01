package handler

import (
	"net/http"

	"evermos/infrasctructure/storage"
	"evermos/internal/service"

	"github.com/labstack/echo/v4"
)

type FotoProdukHandler struct {
	FotoService service.FotoProdukService
	Storage     *storage.LocalStorage
}

func NewFotoProdukHandler(s service.FotoProdukService, st *storage.LocalStorage) *FotoProdukHandler {
	return &FotoProdukHandler{FotoService: s, Storage: st}
}

func (h *FotoProdukHandler) Upload(c echo.Context) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "file diperlukan"})
	}

	path, err := h.Storage.SaveFile(file)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "gagal upload file"})
	}

	return c.JSON(http.StatusOK, echo.Map{"url": path})
}
