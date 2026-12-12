package requests

// CustomerRequest digunakan untuk membuat
// dan memperbarui data nasabah.
type CustomerRequest struct {
	NoRekening string `json:"no_rekening" validate:"required,max=20"`
	Nama       string `json:"nama" validate:"required,min=2,max=120"`
	Alamat     string `json:"alamat" validate:"omitempty,max=1000"`
	NoHP       string `json:"no_hp" validate:"required,min=8,max=20"`
}

// CustomerPatchRequest digunakan untuk
// memperbarui sebagian data nasabah.
type CustomerPatchRequest struct {
	NoRekening *string `json:"no_rekening" validate:"omitempty,max=20"`
	Nama       *string `json:"nama" validate:"omitempty,min=2,max=120"`
	Alamat     *string `json:"alamat" validate:"omitempty,max=1000"`
	NoHP       *string `json:"no_hp" validate:"omitempty,min=8,max=20"`
}
