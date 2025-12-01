package service

import (
	"evermos/internal/domain"
	"evermos/internal/repository"
)

type CategoryService interface {
	GetAll() ([]domain.Category, error)
	Create(cat *domain.Category) error
	Update(cat *domain.Category) error
	Delete(id uint) error
}

type categoryService struct {
	repo repository.CategoryRepository
}

func NewCategoryService(repo repository.CategoryRepository) CategoryService {
	return &categoryService{repo}
}

func (s *categoryService) GetAll() ([]domain.Category, error) {
	return s.repo.GetAll()
}

func (s *categoryService) Create(cat *domain.Category) error {
	return s.repo.Create(cat)
}

func (s *categoryService) Update(cat *domain.Category) error {
	return s.repo.Update(cat)
}

func (s *categoryService) Delete(id uint) error {
	return s.repo.Delete(id)
}
