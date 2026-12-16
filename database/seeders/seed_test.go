package seeders

import (
	"testing"

	"pweb2-cpmk4-H1H024007-paket7/app/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupSeederTest(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}

	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() {
		sqlDB.Close()
	})

	err = db.AutoMigrate(
		&models.WasteType{},
		&models.Customer{},
	)
	if err != nil {
		t.Fatal(err)
	}

	return db
}

func TestSeedCreatesInitialData(t *testing.T) {
	db := setupSeederTest(t)

	if err := Seed(db); err != nil {
		t.Fatal(err)
	}

	var wasteCount int64
	var customerCount int64

	db.Model(&models.WasteType{}).Count(&wasteCount)
	db.Model(&models.Customer{}).Count(&customerCount)

	if wasteCount != 3 {
		t.Errorf("expected 3 waste types, got %d", wasteCount)
	}

	if customerCount != 2 {
		t.Errorf("expected 2 customers, got %d", customerCount)
	}
}

func TestSeedIsIdempotent(t *testing.T) {
	db := setupSeederTest(t)

	if err := Seed(db); err != nil {
		t.Fatal(err)
	}

	if err := Seed(db); err != nil {
		t.Fatal(err)
	}

	var wasteCount int64
	var customerCount int64

	db.Model(&models.WasteType{}).Count(&wasteCount)
	db.Model(&models.Customer{}).Count(&customerCount)

	if wasteCount != 3 {
		t.Errorf("expected 3 waste types after repeated seed, got %d", wasteCount)
	}

	if customerCount != 2 {
		t.Errorf("expected 2 customers after repeated seed, got %d", customerCount)
	}
}
