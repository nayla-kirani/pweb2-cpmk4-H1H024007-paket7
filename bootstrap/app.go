package bootstrap

import (
	"pweb2-cpmk4-H1H024007-paket7/routes"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func NewApp(db *gorm.DB) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: "Bank Sampah Digital API",
	})

	// Endpoint pemeriksaan API dan database.
	app.Get("/health", func(c fiber.Ctx) error {
		sqlDB, err := db.DB()

		if err != nil {
			return c.Status(
				fiber.StatusInternalServerError,
			).JSON(fiber.Map{
				"success": false,
				"message": "Gagal mengakses database",
			})
		}

		if err := sqlDB.Ping(); err != nil {
			return c.Status(
				fiber.StatusServiceUnavailable,
			).JSON(fiber.Map{
				"success": false,
				"message": "Database tidak terhubung",
			})
		}

		return c.JSON(fiber.Map{
			"success": true,
			"message": "Bank Sampah Digital API aktif",
			"data": fiber.Map{
				"api":      "running",
				"database": "connected",
			},
		})
	})

	// Mendaftarkan seluruh endpoint API.
	routes.RegisterRoutes(app, db)

	return app
}
