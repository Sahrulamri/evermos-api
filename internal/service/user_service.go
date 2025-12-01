package service

import (
	"errors"
	"evermos/internal/domain"
	"evermos/internal/dto"
	"evermos/internal/repository"
)

type UserService interface {
	Register(data dto.RegisterRequest) (*domain.User, error)
	Login(data dto.LoginRequest) (*domain.User, error)
	GetProfile(id uint) (*domain.User, error)
	UpdateProfile(id uint, data dto.UpdateUserRequest) error
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo}
}

func (s *userService) Register(data dto.RegisterRequest) (*domain.User, error) {

	existEmail, _ := s.repo.GetByEmail(data.Email)
	if existEmail != nil {
		return nil, errors.New("email sudah digunakan")
	}

	existPhone, _ := s.repo.GetByPhone(data.NoTelp)
	if existPhone != nil {
		return nil, errors.New("no telepon sudah digunakan")
	}

	user := domain.User{
		Nama:         data.Nama,
		Email:        data.Email,
		NoTelp:       data.NoTelp,
		KataSandi:    data.KataSandi,
		JenisKelamin: data.JenisKelamin,
		TanggalLahir: data.TanggalLahir,
		Pekerjaan:    data.Pekerjaan,
	}

	err := s.repo.Create(&user)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *userService) Login(data dto.LoginRequest) (*domain.User, error) {
	user, err := s.repo.GetByEmail(data.Email)
	if err != nil {
		return nil, errors.New("email tidak ditemukan")
	}

	if user.KataSandi != data.KataSandi {
		return nil, errors.New("password salah")
	}

	return user, nil
}

func (s *userService) GetProfile(id uint) (*domain.User, error) {
	return s.repo.GetByID(id)
}

func (s *userService) UpdateProfile(id uint, data dto.UpdateUserRequest) error {
	user, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	user.Nama = data.Nama
	user.Tentang = data.Tentang
	user.Pekerjaan = data.Pekerjaan
	user.JenisKelamin = data.JenisKelamin
	user.TanggalLahir = data.TanggalLahir

	return s.repo.Update(user)
}
