package service

import "evermos/internal/repository"

type LogProdukService interface {
}

type logProdukService struct {
	repo repository.LogProdukRepository
}

func NewLogProdukService(repo repository.LogProdukRepository) LogProdukService {
	return &logProdukService{repo}
}
