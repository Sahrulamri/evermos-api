package domain

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey;autoIncrement"`
	Nama         string    `gorm:"type:varchar(255)"`
	KataSandi    string    `gorm:"type:varchar(255)"`
	NoTelp       string    `gorm:"type:varchar(255);unique"`
	TanggalLahir time.Time `gorm:"type:date"`
	JenisKelamin string    `gorm:"type:varchar(255)"`
	Tentang      string    `gorm:"type:text"`
	Pekerjaan    string    `gorm:"type:varchar(255)"`
	Email        string    `gorm:"type:varchar(255);unique"`
	IDProvinsi   string    `gorm:"type:varchar(255)"`
	IDKota       string    `gorm:"type:varchar(255)"`
	IsAdmin      bool      `gorm:"default:false"`

	Toko    Toko     `gorm:"foreignKey:UserID"`
	Alamat  []Alamat `gorm:"foreignKey:UserID"`
	Trx     []Transaksi `gorm:"foreignKey:UserID"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
