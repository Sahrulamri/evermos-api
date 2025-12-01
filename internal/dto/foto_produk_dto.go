package dto

type FotoProdukResponse struct {
	ID       uint   `json:"id"`
	ProdukID uint   `json:"id_produk"`
	URL      string `json:"url"`
}
