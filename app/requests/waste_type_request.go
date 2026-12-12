package requests

// WasteTypeRequest digunakan untuk membuat
// dan memperbarui data jenis sampah.
type WasteTypeRequest struct {
	Nama       string `json:"nama" validate:"required,min=2,max=80"`
	Satuan     string `json:"satuan" validate:"omitempty,max=10"`
	HargaPerKg int64  `json:"harga_per_kg" validate:"gt=0"`
}

// WasteTypePatchRequest digunakan untuk
// memperbarui sebagian data jenis sampah.
type WasteTypePatchRequest struct {
	Nama       *string `json:"nama" validate:"omitempty,min=2,max=80"`
	Satuan     *string `json:"satuan" validate:"omitempty,max=10"`
	HargaPerKg *int64  `json:"harga_per_kg" validate:"omitempty,gt=0"`
}
