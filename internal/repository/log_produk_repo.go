package repository

import (
	"context"

	"evermos/internal/domain"

	"gorm.io/gorm"
)

type LogProdukRepository interface {
	Create(ctx context.Context, log domain.LogProduk) error
	FindByProdukID(ctx context.Context, produkID uint) ([]domain.LogProduk, error)
	FindAll(ctx context.Context) ([]domain.LogProduk, error)
}

type logProdukRepositoryImpl struct {
	db *gorm.DB
}

func NewLogProdukRepository(db *gorm.DB) LogProdukRepository {
	return &logProdukRepositoryImpl{db: db}
}

// Create menambahkan log perubahan produk
func (r *logProdukRepositoryImpl) Create(ctx context.Context, log domain.LogProduk) error {
	return r.db.WithContext(ctx).Create(&log).Error
}

// FindByProdukID mengambil semua log berdasarkan produk ID
func (r *logProdukRepositoryImpl) FindByProdukID(ctx context.Context, produkID uint) ([]domain.LogProduk, error) {
	var logs []domain.LogProduk
	err := r.db.WithContext(ctx).
		Where("produk_id = ?", produkID).
		Order("created_at DESC").
		Find(&logs).Error

	return logs, err
}

// FindAll mengambil semua log
func (r *logProdukRepositoryImpl) FindAll(ctx context.Context) ([]domain.LogProduk, error) {
	var logs []domain.LogProduk
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Find(&logs).Error

	return logs, err
}
