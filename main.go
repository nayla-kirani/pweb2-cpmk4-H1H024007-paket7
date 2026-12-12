package main

import (
	"log"
	"os"

	"pweb2-cpmk4-H1H024007-paket7/bootstrap"
	"pweb2-cpmk4-H1H024007-paket7/config"
	"pweb2-cpmk4-H1H024007-paket7/database/migrations"
	"pweb2-cpmk4-H1H024007-paket7/database/seeders"

	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

func main() {
	// Membaca konfigurasi dari file .env
	if err := godotenv.Load(); err != nil {
		log.Fatal("File .env tidak ditemukan")
	}

	// Menghubungkan database
	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatalf("Database error: %v", err)
	}

	// Membaca perintah dari terminal
	args := os.Args[1:]

	if len(args) > 0 {
		switch args[0] {

		case "migrate:fresh":
			log.Println("Menjalankan migrasi database...")

			if err := migrations.Fresh(db); err != nil {
				log.Fatalf("Migrasi gagal: %v", err)
			}

			log.Println("Migrasi database selesai!")

		case "seed":
			log.Println("Menjalankan seeder...")

			if err := seeders.Seed(db); err != nil {
				log.Fatalf("Seeder gagal: %v", err)
			}

			log.Println("Seeder selesai!")

		case "serve":
			startServer(db)

		default:
			log.Fatalf(
				"Perintah tidak dikenal: %s. Gunakan migrate:fresh, seed, atau serve.",
				args[0],
			)
		}

		return
	}

	// Tanpa argumen, jalankan server API.
	startServer(db)
}

func startServer(db *gorm.DB) {
	app := bootstrap.NewApp(db)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server berjalan di http://localhost:%s", port)

	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Server gagal dijalankan: %v", err)
	}
}
