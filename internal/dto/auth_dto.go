package dto

type RegisterRequest struct {
	Nama         string `json:"nama" binding:"required"`
	Email        string `json:"email" binding:"required,email"`
	KataSandi    string `json:"kata_sandi" binding:"required"`
	NoTelp       string `json:"notelp" binding:"required"`
	TanggalLahir string `json:"tanggal_lahir"`
	JenisKelamin string `json:"jenis_kelamin"`
	Tentang      string `json:"tentang"`
	Pekerjaan    string `json:"pekerjaan"`
	IDProvinsi   string `json:"id_provinsi"`
	IDKota       string `json:"id_kota"`
}

type LoginRequest struct {
	Email     string `json:"email" binding:"required,email"`
	KataSandi string `json:"kata_sandi" binding:"required"`
}

type AuthResponse struct {
	Token string `json:"token"`
}
