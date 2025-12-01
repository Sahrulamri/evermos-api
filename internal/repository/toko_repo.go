package repository

import (
	"context"
	"evermos/internal/domain"

	"gorm.io/gorm"
)

type TokoRepository interface {
	GetByUserID(ctx context.Context, userID uint) (*domain.Toko, error)
	Create(ctx context.Context, toko *domain.Toko) error
	Update(ctx context.Context, toko *domain.Toko) error
}

type tokoRepository struct {
	db *gorm.DB
}

func NewTokoRepository(db *gorm.DB) TokoRepository {
	return &tokoRepository{db}
}

func (r *tokoRepository) GetByUserID(ctx context.Context, userID uint) (*domain.Toko, error) {
	var toko domain.Toko
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&toko).Error
	return &toko, err
}

func (r *tokoRepository) Create(ctx context.Context, toko *domain.Toko) error {
	return r.db.WithContext(ctx).Create(toko).Error
}

func (r *tokoRepository) Update(ctx context.Context, toko *domain.Toko) error {
	return r.db.WithContext(ctx).Save(toko).Error
}
