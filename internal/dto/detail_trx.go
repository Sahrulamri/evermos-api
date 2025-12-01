package dto

type TrxDetailRequest struct {
	ProdukID int64 `json:"produk_id" validate:"required"`
	Qty      int64 `json:"qty" validate:"required,min=1"`
}

type TrxDetailResponse struct {
	ID       int64   `json:"id"`
	ProdukID int64   `json:"produk_id"`
	Nama     string  `json:"nama,omitempty"` // join optional
	Qty      int64   `json:"qty"`
	Harga    float64 `json:"harga"`
	Subtotal float64 `json:"subtotal"`
}
