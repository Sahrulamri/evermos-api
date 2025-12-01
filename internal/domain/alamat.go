package domain

import "time"

type Alamat struct {
	ID            uint      `gorm:"primaryKey;autoIncrement"`
	UserID        uint      `gorm:"index"` // id_user
	JudulAlamat   string    `gorm:"type:varchar(255)"`
	NamaPenerima  string    `gorm:"type:varchar(255)"`
	NoTelp        string    `gorm:"type:varchar(255)"`
	DetailAlamat  string    `gorm:"type:text"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
