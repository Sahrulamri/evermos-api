package dto

type UpdateUserRequest struct {
	Nama         string `json:"nama"`
	NoTelp       string `json:"notelp"`
	TanggalLahir string `json:"tanggal_lahir"`
	JenisKelamin string `json:"jenis_kelamin"`
	Tentang      string `json:"tentang"`
	Pekerjaan    string `json:"pekerjaan"`
	IDProvinsi   string `json:"id_provinsi"`
	IDKota       string `json:"id_kota"`
}

type UserResponse struct {
	ID           uint   `json:"id"`
	Nama         string `json:"nama"`
	Email        string `json:"email"`
	NoTelp       string `json:"notelp"`
	TanggalLahir string `json:"tanggal_lahir"`
	JenisKelamin string `json:"jenis_kelamin"`
	Tentang      string `json:"tentang"`
	Pekerjaan    string `json:"pekerjaan"`
	IDProvinsi   string `json:"id_provinsi"`
	IDKota       string `json:"id_kota"`
	IsAdmin      bool   `json:"is_admin"`
}
