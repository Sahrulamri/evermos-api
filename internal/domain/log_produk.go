package domain

import "time"

type LogProduk struct {
	ID            uint      `gorm:"primaryKey;autoIncrement"`
	ProdukID      uint      `gorm:"index"`
	NamaProduk    string    `gorm:"type:varchar(255)"`
	Slug          string    `gorm:"type:varchar(255)"`
	HargaReseller string    `gorm:"type:varchar(255)"`
	HargaKonsumen string    `gorm:"type:varchar(255)"`
	Deskripsi     string    `gorm:"type:text"`

	TokoID     uint `gorm:"index"`
	CategoryID uint `gorm:"index"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
