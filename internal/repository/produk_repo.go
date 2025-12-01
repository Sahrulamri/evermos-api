package repository

import (
	"context"
	"evermos/internal/domain"

	"gorm.io/gorm"
)

type ProdukRepository interface {
	GetAll(ctx context.Context) ([]domain.Produk, error)
	GetByID(ctx context.Context, id uint) (*domain.Produk, error)
	Create(ctx context.Context, produk *domain.Produk) error
	Update(ctx context.Context, produk *domain.Produk) error
	Delete(ctx context.Context, id uint) error
}

type produkRepository struct {
	db *gorm.DB
}

func NewProdukRepository(db *gorm.DB) ProdukRepository {
	return &produkRepository{db}
}

func (r *produkRepository) GetAll(ctx context.Context) ([]domain.Produk, error) {
	var list []domain.Produk
	err := r.db.WithContext(ctx).Preload("FotoProduk").Find(&list).Error
	return list, err
}

func (r *produkRepository) GetByID(ctx context.Context, id uint) (*domain.Produk, error) {
	var p domain.Produk
	err := r.db.WithContext(ctx).Preload("FotoProduk").First(&p, id).Error
	return &p, err
}

func (r *produkRepository) Create(ctx context.Context, produk *domain.Produk) error {
	return r.db.WithContext(ctx).Create(produk).Error
}

func (r *produkRepository) Update(ctx context.Context, produk *domain.Produk) error {
	return r.db.WithContext(ctx).Save(produk).Error
}

func (r *produkRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Produk{}, id).Error
}
