package requests

// DepositRequest digunakan untuk membuat
// dan memperbarui seluruh data transaksi deposit.
type DepositRequest struct {
	CustomerID  uint    `json:"customer_id" validate:"required,gt=0"`
	WasteTypeID uint    `json:"waste_type_id" validate:"required,gt=0"`
	BeratKg     float64 `json:"berat_kg" validate:"required,gt=0"`
	Tanggal     string  `json:"tanggal" validate:"required,datetime=2006-01-02"`
	Keterangan  string  `json:"keterangan" validate:"omitempty,max=1000"`
}

// DepositPatchRequest digunakan untuk memperbarui
// sebagian data transaksi deposit.
type DepositPatchRequest struct {
	CustomerID  *uint    `json:"customer_id" validate:"omitempty,gt=0"`
	WasteTypeID *uint    `json:"waste_type_id" validate:"omitempty,gt=0"`
	BeratKg     *float64 `json:"berat_kg" validate:"omitempty,gt=0"`
	Tanggal     *string  `json:"tanggal" validate:"omitempty,datetime=2006-01-02"`
	Keterangan  *string  `json:"keterangan" validate:"omitempty,max=1000"`
}
