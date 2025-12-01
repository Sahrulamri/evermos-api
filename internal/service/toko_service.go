package service

import (
	"evermos/internal/domain"
	"evermos/internal/repository"
)

type TokoService interface {
	CreateDefaultToko(userID uint) error
	GetMyToko(userID uint) (*domain.Toko, error)
	Update(toko *domain.Toko) error
}

type tokoService struct {
	repo repository.TokoRepository
}

func NewTokoService(repo repository.TokoRepository) TokoService {
	return &tokoService{repo}
}

func (s *tokoService) CreateDefaultToko(userID uint) error {
	toko := domain.Toko{
		NamaToko: "Toko User " + string(rune(userID)),
		IDUser:   userID,
	}

	return s.repo.Create(&toko)
}

func (s *tokoService) GetMyToko(userID uint) (*domain.Toko, error) {
	return s.repo.GetByUserID(userID)
}

func (s *tokoService) Update(toko *domain.Toko) error {
	return s.repo.Update(toko)
}
