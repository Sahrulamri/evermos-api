package domain

import "time"

type Toko struct {
	ID       uint      `gorm:"primaryKey;autoIncrement"`
	UserID   uint      `gorm:"index"`                     // id_user
	NamaToko string    `gorm:"type:varchar(255)"`
	URLFoto  string    `gorm:"type:varchar(255)"`         // url_foto

	Produk []Produk `gorm:"foreignKey:TokoID"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
