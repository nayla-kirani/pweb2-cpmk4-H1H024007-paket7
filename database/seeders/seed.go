package seeders

import (
	"fmt"

	"pweb2-cpmk4-H1H024007-paket7/app/models"

	"gorm.io/gorm"
)

func Seed(db *gorm.DB) error {
	fmt.Println("Memulai pengisian data awal...")

	// Data awal jenis sampah.
	wasteTypes := []models.WasteType{
		{
			Nama:       "Plastik",
			Satuan:     "kg",
			HargaPerKg: 3000,
		},
		{
			Nama:       "Kertas",
			Satuan:     "kg",
			HargaPerKg: 2000,
		},
		{
			Nama:       "Kardus",
			Satuan:     "kg",
			HargaPerKg: 2500,
		},
	}

	for _, item := range wasteTypes {
		var existing models.WasteType

		err := db.Where("nama = ?", item.Nama).
			Attrs(item).
			FirstOrCreate(&existing).Error

		if err != nil {
			return fmt.Errorf(
				"gagal memasukkan jenis sampah %s: %w",
				item.Nama,
				err,
			)
		}
	}

	// Data awal nasabah untuk pengujian.
	customers := []models.Customer{
		{
			NoRekening: "BS-0001",
			Nama:       "Nasabah Demo 1",
			Alamat:     "Alamat Contoh 1",
			NoHP:       "0000000000",
		},
		{
			NoRekening: "BS-0002",
			Nama:       "Nasabah Demo 2",
			Alamat:     "Alamat Contoh 2",
			NoHP:       "0000000000",
		},
	}

	for _, item := range customers {
		var existing models.Customer

		err := db.Where(
			"no_rekening = ?", item.NoRekening,
		).Attrs(item).FirstOrCreate(&existing).Error

		if err != nil {
			return fmt.Errorf(
				"gagal memasukkan nasabah %s: %w",
				item.NoRekening,
				err,
			)
		}
	}

	fmt.Println("Data awal berhasil dimasukkan!")
	fmt.Println("3 jenis sampah dan 2 nasabah tersedia.")

	return nil
}
