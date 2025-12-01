package dto

type CreateProdukRequest struct {
	NamaProduk     string `json:"nama_produk" binding:"required"`
	Slug           string `json:"slug" binding:"required"`
	HargaReseller  string `json:"harga_reseller" binding:"required"`
	HargaKonsumen  string `json:"harga_konsumen" binding:"required"`
	Stok           int    `json:"stok" binding:"required"`
	Deskripsi      string `json:"deskripsi" binding:"required"`
	CategoryID     uint   `json:"id_category" binding:"required"`
}

type UpdateProdukRequest struct {
	NamaProduk     string `json:"nama_produk"`
	Slug           string `json:"slug"`
	HargaReseller  string `json:"harga_reseller"`
	HargaKonsumen  string `json:"harga_konsumen"`
	Stok           int    `json:"stok"`
	Deskripsi      string `json:"deskripsi"`
	CategoryID     uint   `json:"id_category"`
}

type ProdukResponse struct {
	ID            uint   `json:"id"`
	TokoID        uint   `json:"id_toko"`
	CategoryID    uint   `json:"id_category"`
	NamaProduk    string `json:"nama_produk"`
	Slug          string `json:"slug"`
	HargaReseller string `json:"harga_reseller"`
	HargaKonsumen string `json:"harga_konsumen"`
	Stok          int    `json:"stok"`
	Deskripsi     string `json:"deskripsi"`
}
