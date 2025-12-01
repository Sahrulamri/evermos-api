package service

import (
	"evermos/internal/repository"
)

type FotoProdukService interface {
	AddFoto(idProduk uint, url string) error
	DeleteAllByProduk(idProduk uint) error
	GetByProduk(id uint) ([]string, error)
}

type fotoProdukService struct {
	repo repository.FotoProdukRepository
}

func NewFotoProdukService(repo repository.FotoProdukRepository) FotoProdukService {
	return &fotoProdukService{repo}
}

func (s *fotoProdukService) AddFoto(idProduk uint, url string) error {
	return s.repo.Create(idProduk, url)
}

func (s *fotoProdukService) DeleteAllByProduk(idProduk uint) error {
	return s.repo.DeleteAll(idProduk)
}

func (s *fotoProdukService) GetByProduk(id uint) ([]string, error) {
	return s.repo.GetByProduk(id)
}
