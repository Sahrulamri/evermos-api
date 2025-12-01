package domain

import "time"

type FotoProduk struct {
	ID        uint      `gorm:"primaryKey;autoIncrement"`
	ProdukID  uint      `gorm:"index"`
	URL       string    `gorm:"type:varchar(255)"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
