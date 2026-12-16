package config

import (
	"strings"
	"testing"
)

func TestConnectDatabaseIncompleteConfig(t *testing.T) {
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")

	db, err := ConnectDatabase()

	if err == nil {
		t.Fatal("expected error for incomplete database configuration")
	}

	if db != nil {
		t.Error("expected nil database connection")
	}

	if !strings.Contains(err.Error(), "konfigurasi database belum lengkap") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestConnectDatabaseUnavailable(t *testing.T) {
	t.Setenv("DB_HOST", "127.0.0.1")
	t.Setenv("DB_PORT", "1")
	t.Setenv("DB_USER", "test")
	t.Setenv("DB_PASSWORD", "test")
	t.Setenv("DB_NAME", "test_db")

	db, err := ConnectDatabase()

	if err == nil {
		if db != nil {
			sqlDB, _ := db.DB()
			sqlDB.Close()
		}
		t.Fatal("expected error because MySQL is unavailable")
	}

	if db != nil {
		t.Error("expected nil database connection")
	}

	t.Logf("Connection failure handled correctly: %v", err)
}
