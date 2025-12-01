package dto

type CreateTrxRequest struct {
	AlamatPengiriman uint                     `json:"alamat_pengiriman" binding:"required"`
	MethodBayar      string                   `json:"method_bayar" binding:"required"`
	Produk           []CreateTrxProdukRequest `json:"produk" binding:"required"`
}

type CreateTrxProdukRequest struct {
	ProdukID  uint `json:"id_produk" binding:"required"`
	Kuantitas int  `json:"kuantitas" binding:"required"`
}

type TrxResponse struct {
	ID               uint   `json:"id"`
	UserID           uint   `json:"id_user"`
	AlamatPengiriman uint   `json:"alamat_pengiriman"`
	HargaTotal       int    `json:"harga_total"`
	KodeInvoice      string `json:"kode_invoice"`
	MethodBayar      string `json:"method_bayar"`
}
