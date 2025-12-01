package service

import (
	"errors"
	"evermos/internal/domain"
	"evermos/internal/dto"
	"evermos/internal/repository"
)

type ProdukService interface {
	GetAll(filter dto.ProdukFilter) ([]domain.Produk, error)
	GetByID(id uint) (*domain.Produk, error)
	Create(userID uint, data dto.CreateProdukRequest) error
	Update(userID, id uint, data dto.UpdateProdukRequest) error
	Delete(userID, id uint) error
}

type produkService struct {
	repo     repository.ProdukRepository
	tokoRepo repository.TokoRepository
}

func NewProdukService(repo repository.ProdukRepository, tokoRepo repository.TokoRepository) ProdukService {
	return &produkService{repo, tokoRepo}
}

func (s *produkService) GetAll(filter dto.ProdukFilter) ([]domain.Produk, error) {
	return s.repo.GetAll(filter)
}

func (s *produkService) GetByID(id uint) (*domain.Produk, error) {
	return s.repo.GetByID(id)
}

func (s *produkService) Create(userID uint, data dto.CreateProdukRequest) error {

	toko, err := s.tokoRepo.GetByUserID(userID)
	if err != nil {
		return errors.New("toko tidak ditemukan")
	}

	p := domain.Produk{
		NamaProduk:    data.NamaProduk,
		Slug:          data.Slug,
		HargaReseller: data.HargaReseller,
		HargaKonsumen: data.HargaKonsumen,
		Stok:          data.Stok,
		Deskripsi:     data.Deskripsi,
		IDToko:        toko.ID,
		IDCategory:    data.IDCategory,
	}

	return s.repo.Create(&p)
}

func (s *produkService) Update(userID, id uint, data dto.UpdateProdukRequest) error {
	produk, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	toko, _ := s.tokoRepo.GetByUserID(userID)
	if produk.IDToko != toko.ID {
		return errors.New("tidak boleh edit produk toko lain")
	}

	produk.NamaProduk = data.NamaProduk
	produk.Slug = data.Slug
	produk.HargaReseller = data.HargaReseller
	produk.HargaKonsumen = data.HargaKonsumen
	produk.Stok = data.Stok
	produk.Deskripsi = data.Deskripsi
	produk.IDCategory = data.IDCategory

	return s.repo.Update(produk)
}

func (s *produkService) Delete(userID, id uint) error {
	produk, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	toko, _ := s.tokoRepo.GetByUserID(userID)
	if produk.IDToko != toko.ID {
		return errors.New("tidak boleh hapus produk toko lain")
	}

	return s.repo.Delete(id)
}
