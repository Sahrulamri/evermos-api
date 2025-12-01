package dto

type UpdateTokoRequest struct {
	NamaToko string `json:"nama_toko"`
}

type TokoResponse struct {
	ID       uint   `json:"id"`
	UserID   uint   `json:"id_user"`
	NamaToko string `json:"nama_toko"`
	URLFoto  string `json:"url_foto"`
}
