package domain

import "time"

type Produk struct {
	ID             uint      `gorm:"primaryKey;autoIncrement"`
	NamaProduk     string    `gorm:"type:varchar(255)"`
	Slug           string    `gorm:"type:varchar(255)"`
	HargaReseller  string    `gorm:"type:varchar(255)"`
	HargaKonsumen  string    `gorm:"type:varchar(255)"`
	Stok           int
	Deskripsi      string    `gorm:"type:text"`

	TokoID     uint         `gorm:"index"`
	CategoryID uint         `gorm:"index"`

	FotoProduk []FotoProduk `gorm:"foreignKey:ProdukID"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
