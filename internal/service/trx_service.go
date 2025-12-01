package service

import (
	"errors"
	"evermos/internal/domain"
	"evermos/internal/dto"
	"evermos/internal/repository"
)

type TrxService interface {
	Create(userID uint, data dto.CreateTrxRequest) error
	GetByUser(userID uint) ([]domain.Trx, error)
	AdminList() ([]domain.Trx, error)
}

type trxService struct {
	repo     repository.TrxRepository
	prodRepo repository.ProdukRepository
	logRepo  repository.LogProdukRepository
}

func NewTrxService(
	repo repository.TrxRepository,
	prod repository.ProdukRepository,
	log repository.LogProdukRepository,
) TrxService {
	return &trxService{repo, prod, log}
}

func (s *trxService) Create(userID uint, data dto.CreateTrxRequest) error {

	total := 0

	for _, item := range data.Items {
		produk, err := s.prodRepo.GetByID(item.IDProduk)
		if err != nil {
			return errors.New("produk tidak ditemukan")
		}
		total += produk.HargaKonsumen * item.Kuantitas

		log := domain.LogProduk{
			IDProduk:      produk.ID,
			NamaProduk:    produk.NamaProduk,
			Slug:          produk.Slug,
			HargaReseller: produk.HargaReseller,
			HargaKonsumen: produk.HargaKonsumen,
			Deskripsi:     produk.Deskripsi,
			IDToko:        produk.IDToko,
			IDCategory:    produk.IDCategory,
		}
		s.logRepo.Create(&log)
	}

	trx := domain.Trx{
		IDUser:           userID,
		AlamatPengiriman: data.AlamatPengiriman,
		HargaTotal:       total,
		KodeInvoice:      data.KodeInvoice,
		MethodBayar:      data.MethodBayar,
	}

	return s.repo.Create(&trx)
}

func (s *trxService) GetByUser(userID uint) ([]domain.Trx, error) {
	return s.repo.GetByUserID(userID)
}

func (s *trxService) AdminList() ([]domain.Trx, error) {
	return s.repo.GetAll()
}
