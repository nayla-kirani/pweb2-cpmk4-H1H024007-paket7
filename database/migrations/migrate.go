package migrations

import (
	"fmt"

	"pweb2-cpmk4-H1H024007-paket7/app/models"

	"gorm.io/gorm"
)

// Fresh menghapus tabel aplikasi lama,
// kemudian membuat ulang seluruh struktur database.
func Fresh(db *gorm.DB) error {
	fmt.Println("Memulai migrasi database...")

	// Menghapus tabel anak terlebih dahulu.
	if err := db.Migrator().DropTable(
		&models.Withdrawal{},
		&models.Deposit{},
		&models.WasteType{},
		&models.Customer{},
		&models.User{},
	); err != nil {
		return fmt.Errorf("gagal menghapus tabel lama: %w", err)
	}

	fmt.Println("Tabel lama berhasil dibersihkan.")

	// Membuat seluruh tabel dan relasinya.
	if err := db.AutoMigrate(
		&models.User{},
		&models.Customer{},
		&models.WasteType{},
		&models.Deposit{},
		&models.Withdrawal{},
	); err != nil {
		return fmt.Errorf("gagal membuat tabel: %w", err)
	}

	fmt.Println("Migrasi berhasil!")
	fmt.Println("Seluruh tabel dan relasi berhasil dibuat.")

	return nil
}
