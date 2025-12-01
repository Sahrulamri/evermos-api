package repository

import (
	"context"
	"evermos/internal/domain"

	"gorm.io/gorm"
)

type FotoProdukRepository interface {
	Create(ctx context.Context, foto *domain.FotoProduk) error
	DeleteByProduk(ctx context.Context, produkID uint) error
}

type fotoProdukRepository struct {
	db *gorm.DB
}

func NewFotoProdukRepository(db *gorm.DB) FotoProdukRepository {
	return &fotoProdukRepository{db}
}

func (r *fotoProdukRepository) Create(ctx context.Context, foto *domain.FotoProduk) error {
	return r.db.WithContext(ctx).Create(foto).Error
}

func (r *fotoProdukRepository) DeleteByProduk(ctx context.Context, produkID uint) error {
	return r.db.WithContext(ctx).Where("produk_id = ?", produkID).Delete(&domain.FotoProduk{}).Error
}
