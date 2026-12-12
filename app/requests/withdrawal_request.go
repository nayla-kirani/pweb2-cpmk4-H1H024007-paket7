package requests

// WithdrawalRequest digunakan untuk membuat
// dan memperbarui seluruh data transaksi penarikan.
type WithdrawalRequest struct {
	CustomerID uint   `json:"customer_id" validate:"required,gt=0"`
	Nominal    int64  `json:"nominal" validate:"required,gt=0"`
	Tanggal    string `json:"tanggal" validate:"required,datetime=2006-01-02"`
	Keterangan string `json:"keterangan" validate:"omitempty,max=1000"`
}

// WithdrawalPatchRequest digunakan untuk memperbarui
// sebagian data transaksi penarikan.
type WithdrawalPatchRequest struct {
	CustomerID *uint   `json:"customer_id" validate:"omitempty,gt=0"`
	Nominal    *int64  `json:"nominal" validate:"omitempty,gt=0"`
	Tanggal    *string `json:"tanggal" validate:"omitempty,datetime=2006-01-02"`
	Keterangan *string `json:"keterangan" validate:"omitempty,max=1000"`
}
