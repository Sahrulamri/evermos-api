package domain

import "time"

type DetailTrx struct {
	ID           uint      `gorm:"primaryKey;autoIncrement"`
	TransaksiID  uint      `gorm:"index"` // id_trx
	LogProdukID  uint      `gorm:"index"` // id_log_produk
	TokoID       uint      `gorm:"index"`
	Kuantitas    int
	HargaTotal   int

	CreatedAt time.Time
	UpdatedAt time.Time
}
