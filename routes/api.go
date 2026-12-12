package routes

import (
	"pweb2-cpmk4-H1H024007-paket7/app/controllers"
	"pweb2-cpmk4-H1H024007-paket7/app/middleware"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func RegisterRoutes(app *fiber.App, db *gorm.DB) {

	// Prefix utama API versi 1.
	api := app.Group("/api/v1")

	// ==========================================
	// DEPOSITS
	// ==========================================

	depositController := controllers.NewDepositController(db)

	// GET: menampilkan seluruh transaksi deposit.
	api.Get(
		"/deposits",
		depositController.Index,
	)

	// GET: menampilkan detail transaksi deposit.
	api.Get(
		"/deposits/:id",
		depositController.Show,
	)

	// POST: menambahkan transaksi deposit.
	api.Post(
		"/deposits",
		middleware.RequireJWT(),
		depositController.Store,
	)

	// PUT: memperbarui seluruh transaksi deposit.
	api.Put(
		"/deposits/:id",
		middleware.RequireJWT(),
		depositController.Update,
	)

	// PATCH: memperbarui sebagian transaksi deposit.
	api.Patch(
		"/deposits/:id",
		middleware.RequireJWT(),
		depositController.Patch,
	)

	// DELETE: menghapus transaksi deposit.
	api.Delete(
		"/deposits/:id",
		middleware.RequireJWT(),
		depositController.Destroy,
	)

	// ==========================================
	// AUTHENTICATION
	// ==========================================

	authController := controllers.NewAuthController(db)

	auth := api.Group("/auth")

	// Register.
	auth.Post("/register", authController.Register)

	// Login.
	auth.Post("/login", authController.Login)

	// Profil pengguna dengan JWT.
	auth.Get(
		"/me",
		middleware.RequireJWT(),
		authController.Me,
	)

	// ==========================================
	// CUSTOMERS
	// ==========================================

	customerController := controllers.NewCustomerController(db)

	// GET: menampilkan seluruh nasabah.
	api.Get(
		"/customers",
		customerController.Index,
	)

	// GET: menampilkan detail nasabah.
	api.Get(
		"/customers/:id",
		customerController.Show,
	)

	// POST: menambahkan nasabah.
	// Wajib menggunakan JWT.
	api.Post(
		"/customers",
		middleware.RequireJWT(),
		customerController.Store,
	)

	// PUT: memperbarui seluruh data nasabah.
	// Wajib menggunakan JWT.
	api.Put(
		"/customers/:id",
		middleware.RequireJWT(),
		customerController.Update,
	)

	// PATCH: memperbarui sebagian data nasabah.
	// Wajib menggunakan JWT.
	api.Patch(
		"/customers/:id",
		middleware.RequireJWT(),
		customerController.Patch,
	)

	// DELETE: menghapus nasabah.
	// Wajib menggunakan JWT.
	api.Delete(
		"/customers/:id",
		middleware.RequireJWT(),
		customerController.Destroy,
	)

	// ==========================================
	// WASTE TYPES
	// ==========================================

	wasteTypeController := controllers.NewWasteTypeController(db)

	// GET: menampilkan seluruh jenis sampah.
	api.Get(
		"/waste-types",
		wasteTypeController.Index,
	)

	// GET: menampilkan detail jenis sampah.
	api.Get(
		"/waste-types/:id",
		wasteTypeController.Show,
	)

	// POST: menambahkan jenis sampah.
	api.Post(
		"/waste-types",
		middleware.RequireJWT(),
		wasteTypeController.Store,
	)

	// PUT: memperbarui seluruh data jenis sampah.
	api.Put(
		"/waste-types/:id",
		middleware.RequireJWT(),
		wasteTypeController.Update,
	)

	// PATCH: memperbarui sebagian data jenis sampah.
	api.Patch(
		"/waste-types/:id",
		middleware.RequireJWT(),
		wasteTypeController.Patch,
	)

	// DELETE: menghapus jenis sampah.
	api.Delete(
		"/waste-types/:id",
		middleware.RequireJWT(),
		wasteTypeController.Destroy,
	)

	// ==========================================
	// WITHDRAWALS
	// ==========================================

	withdrawalController := controllers.NewWithdrawalController(db)

	// GET: menampilkan seluruh transaksi penarikan.
	api.Get(
		"/withdrawals",
		withdrawalController.Index,
	)

	// GET: menampilkan detail penarikan.
	api.Get(
		"/withdrawals/:id",
		withdrawalController.Show,
	)

	// GET: menampilkan riwayat mutasi nasabah.
	api.Get(
		"/customers/:id/mutations",
		customerController.Mutations,
	)

	// POST: menambahkan transaksi penarikan.
	api.Post(
		"/withdrawals",
		middleware.RequireJWT(),
		withdrawalController.Store,
	)

	// PUT: memperbarui seluruh transaksi penarikan.
	api.Put(
		"/withdrawals/:id",
		middleware.RequireJWT(),
		withdrawalController.Update,
	)

	// PATCH: memperbarui sebagian transaksi penarikan.
	api.Patch(
		"/withdrawals/:id",
		middleware.RequireJWT(),
		withdrawalController.Patch,
	)

	// DELETE: menghapus transaksi penarikan.
	api.Delete(
		"/withdrawals/:id",
		middleware.RequireJWT(),
		withdrawalController.Destroy,
	)
}
