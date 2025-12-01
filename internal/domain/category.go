package domain

import "time"

type Category struct {
	ID          uint      `gorm:"primaryKey;autoIncrement"`
	NamaCategory string    `gorm:"type:varchar(255)"`

	Produk []Produk `gorm:"foreignKey:CategoryID"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
