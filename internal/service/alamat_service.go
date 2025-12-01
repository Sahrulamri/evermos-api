package service

import (
	"errors"
	"evermos/internal/domain"
	"evermos/internal/dto"
	"evermos/internal/repository"
)

type AlamatService interface {
	GetAll(userID uint) ([]domain.Alamat, error)
	Create(userID uint, data dto.CreateAlamatRequest) error
	Update(userID, id uint, data dto.UpdateAlamatRequest) error
	Delete(userID, id uint) error
}

type alamatService struct {
	repo repository.AlamatRepository
}

func NewAlamatService(repo repository.AlamatRepository) AlamatService {
	return &alamatService{repo}
}

func (s *alamatService) GetAll(userID uint) ([]domain.Alamat, error) {
	return s.repo.GetByUserID(userID)
}

func (s *alamatService) Create(userID uint, data dto.CreateAlamatRequest) error {
	alamat := domain.Alamat{
		IDUser:       userID,
		JudulAlamat:  data.JudulAlamat,
		NamaPenerima: data.NamaPenerima,
		NoTelp:       data.NoTelp,
		DetailAlamat: data.DetailAlamat,
	}

	return s.repo.Create(&alamat)
}

func (s *alamatService) Update(userID, id uint, data dto.UpdateAlamatRequest) error {
	alamat, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if alamat.IDUser != userID {
		return errors.New("tidak boleh edit alamat user lain")
	}

	alamat.JudulAlamat = data.JudulAlamat
	alamat.NamaPenerima = data.NamaPenerima
	alamat.NoTelp = data.NoTelp
	alamat.DetailAlamat = data.DetailAlamat

	return s.repo.Update(alamat)
}

func (s *alamatService) Delete(userID, id uint) error {
	alamat, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	if alamat.IDUser != userID {
		return errors.New("tidak boleh hapus alamat user lain")
	}

	return s.repo.Delete(alamat)
}
