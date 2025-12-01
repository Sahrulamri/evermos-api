package repository

import (
	"context"
	"evermos/internal/domain"

	"gorm.io/gorm"
)

type TrxRepository interface {
	Create(ctx context.Context, trx *domain.Trx) error
	GetByUser(ctx context.Context, userID uint) ([]domain.Trx, error)
}

type trxRepository struct {
	db *gorm.DB
}

func NewTrxRepository(db *gorm.DB) TrxRepository {
	return &trxRepository{db}
}

func (r *trxRepository) Create(ctx context.Context, trx *domain.Trx) error {
	return r.db.WithContext(ctx).Create(trx).Error
}

func (r *trxRepository) GetByUser(ctx context.Context, userID uint) ([]domain.Trx, error) {
	var trs []domain.Trx
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&trs).Error
	return trs, err
}
