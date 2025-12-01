package domain

import "time"

type Transaksi struct {
	ID              uint        `gorm:"primaryKey;autoIncrement"`
	UserID          uint        `gorm:"index"`
	AlamatPengiriman uint       `gorm:"index"` // alamat_pengiriman
	HargaTotal      int
	KodeInvoice     string      `gorm:"type:varchar(255)"`
	MethodBayar     string      `gorm:"type:varchar(255)"`

	DetailTrx []DetailTrx `gorm:"foreignKey:TransaksiID"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
