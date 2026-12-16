package migrations

import (
	"testing"

	"pweb2-cpmk4-H1H024007-paket7/app/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestFreshMigration(t *testing.T) {
	db, err := gorm.Open(
		sqlite.Open("file::memory:?cache=shared"),
		&gorm.Config{},
	)
	if err != nil {
		t.Fatalf("failed to connect test database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()

	if err := Fresh(db); err != nil {
		t.Fatalf("migration failed: %v", err)
	}

	tests := []struct {
		name  string
		model any
	}{
		{"users", &models.User{}},
		{"customers", &models.Customer{}},
		{"waste_types", &models.WasteType{}},
		{"deposits", &models.Deposit{}},
		{"withdrawals", &models.Withdrawal{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !db.Migrator().HasTable(tt.model) {
				t.Errorf("table %s was not created", tt.name)
			}
		})
	}
}
