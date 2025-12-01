package repository

import (
	"context"
	"evermos/internal/domain"

	"gorm.io/gorm"
)

type AlamatRepository interface {
	GetByUser(ctx context.Context, userID uint) ([]domain.Alamat, error)
	Create(ctx context.Context, alamat *domain.Alamat) error
	Update(ctx context.Context, alamat *domain.Alamat) error
	Delete(ctx context.Context, id uint) error
}

type alamatRepository struct {
	db *gorm.DB
}

func NewAlamatRepository(db *gorm.DB) AlamatRepository {
	return &alamatRepository{db}
}

func (r *alamatRepository) GetByUser(ctx context.Context, userID uint) ([]domain.Alamat, error) {
	var list []domain.Alamat
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&list).Error
	return list, err
}

func (r *alamatRepository) Create(ctx context.Context, alamat *domain.Alamat) error {
	return r.db.WithContext(ctx).Create(alamat).Error
}

func (r *alamatRepository) Update(ctx context.Context, alamat *domain.Alamat) error {
	return r.db.WithContext(ctx).Save(alamat).Error
}

func (r *alamatRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&domain.Alamat{}, id).Error
}
