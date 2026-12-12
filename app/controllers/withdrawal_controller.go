package controllers

import (
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"pweb2-cpmk4-H1H024007-paket7/app/models"
	"pweb2-cpmk4-H1H024007-paket7/app/requests"
	"pweb2-cpmk4-H1H024007-paket7/app/resources"
)

type WithdrawalController struct {
	DB       *gorm.DB
	Validate *validator.Validate
}

func NewWithdrawalController(db *gorm.DB) *WithdrawalController {
	return &WithdrawalController{
		DB:       db,
		Validate: validator.New(),
	}
}

// Memeriksa ID transaksi.
func parseWithdrawalID(id string) (uint, error) {
	value, err := strconv.ParseUint(id, 10, 64)

	if err != nil || value == 0 {
		return 0, errors.New("ID withdrawal tidak valid")
	}

	return uint(value), nil
}

// Mengunci data nasabah agar pemeriksaan saldo
// tetap konsisten ketika transaksi berlangsung.
func lockWithdrawalCustomers(tx *gorm.DB, ids ...uint) error {
	unique := make(map[uint]bool)
	var customerIDs []uint

	for _, id := range ids {
		if !unique[id] {
			unique[id] = true
			customerIDs = append(customerIDs, id)
		}
	}

	sort.Slice(customerIDs, func(i, j int) bool {
		return customerIDs[i] < customerIDs[j]
	})

	for _, id := range customerIDs {
		var customer models.Customer

		if err := tx.
			Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&customer, id).Error; err != nil {
			return err
		}
	}

	return nil
}

// Menghitung saldo nasabah berdasarkan transaksi.
func getCustomerBalance(db *gorm.DB, customerID uint) (int64, error) {
	var totalDeposit int64
	var totalWithdrawal int64

	if err := db.Model(&models.Deposit{}).
		Where("customer_id = ?", customerID).
		Select("COALESCE(SUM(total), 0)").
		Scan(&totalDeposit).Error; err != nil {
		return 0, err
	}

	if err := db.Model(&models.Withdrawal{}).
		Where("customer_id = ?", customerID).
		Select("COALESCE(SUM(nominal), 0)").
		Scan(&totalWithdrawal).Error; err != nil {
		return 0, err
	}

	return totalDeposit - totalWithdrawal, nil
}

// GET: menampilkan seluruh transaksi withdrawal.
func (wc *WithdrawalController) Index(c fiber.Ctx) error {
	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		return resources.Failure(c, 422, "Nomor halaman tidak valid", nil)
	}

	perPage, err := strconv.Atoi(c.Query("per_page", "10"))
	if err != nil || perPage < 1 || perPage > 100 {
		return resources.Failure(c, 422, "Jumlah data harus 1 sampai 100", nil)
	}

	query := wc.DB.Model(&models.Withdrawal{})

	var total int64

	if err := query.Count(&total).Error; err != nil {
		return resources.Failure(c, 500, "Gagal menghitung transaksi withdrawal", nil)
	}

	withdrawals := []models.Withdrawal{}
	offset := (page - 1) * perPage

	if err := query.
		Preload("Customer").
		Order("tanggal DESC").
		Limit(perPage).
		Offset(offset).
		Find(&withdrawals).Error; err != nil {
		return resources.Failure(c, 500, "Gagal mengambil transaksi withdrawal", nil)
	}

	totalPages := int((total + int64(perPage) - 1) / int64(perPage))

	return resources.Success(
		c, 200, "Data transaksi withdrawal berhasil diambil",
		withdrawals,
		fiber.Map{
			"page":        page,
			"per_page":    perPage,
			"total":       total,
			"total_pages": totalPages,
		},
	)
}

// GET: menampilkan detail transaksi withdrawal.
func (wc *WithdrawalController) Show(c fiber.Ctx) error {
	id, err := parseWithdrawalID(c.Params("id"))
	if err != nil {
		return resources.Failure(c, 400, err.Error(), nil)
	}

	var withdrawal models.Withdrawal

	if err := wc.DB.
		Preload("Customer").
		First(&withdrawal, id).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Transaksi withdrawal tidak ditemukan", nil)
		}

		return resources.Failure(c, 500, "Gagal mengambil detail withdrawal", nil)
	}

	return resources.Success(
		c, 200, "Detail transaksi withdrawal berhasil diambil",
		withdrawal, nil,
	)
}

// POST: menambahkan transaksi withdrawal.
func (wc *WithdrawalController) Store(c fiber.Ctx) error {
	var req requests.WithdrawalRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(c, 400, "Format JSON tidak valid", nil)
	}

	req.Keterangan = strings.TrimSpace(req.Keterangan)

	if err := wc.Validate.Struct(req); err != nil {
		return resources.Failure(c, 422, "Validasi withdrawal gagal", nil)
	}

	tanggal, err := time.Parse("2006-01-02", req.Tanggal)
	if err != nil {
		return resources.Failure(c, 422, "Format tanggal harus YYYY-MM-DD", nil)
	}

	tx := wc.DB.Begin()

	if tx.Error != nil {
		return resources.Failure(c, 500, "Gagal memulai transaksi database", nil)
	}

	if err := lockWithdrawalCustomers(tx, req.CustomerID); err != nil {
		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Nasabah tidak ditemukan", nil)
		}

		return resources.Failure(c, 500, "Gagal memeriksa nasabah", nil)
	}

	saldo, err := getCustomerBalance(tx, req.CustomerID)
	if err != nil {
		tx.Rollback()
		return resources.Failure(c, 500, "Gagal menghitung saldo nasabah", nil)
	}

	if req.Nominal > saldo {
		tx.Rollback()
		return resources.Failure(c, 422, "Saldo tidak mencukupi untuk penarikan", fiber.Map{
			"saldo_tersedia": saldo,
			"nominal":        req.Nominal,
		})
	}

	withdrawal := models.Withdrawal{
		CustomerID: req.CustomerID,
		Nominal:    req.Nominal,
		Tanggal:    tanggal,
		Keterangan: req.Keterangan,
	}

	if err := tx.Create(&withdrawal).Error; err != nil {
		tx.Rollback()
		return resources.Failure(c, 500, "Gagal menyimpan transaksi withdrawal", nil)
	}

	if err := tx.Commit().Error; err != nil {
		return resources.Failure(c, 500, "Gagal menyelesaikan transaksi database", nil)
	}

	return resources.Success(
		c, 201, "Transaksi withdrawal berhasil ditambahkan",
		withdrawal, nil,
	)
}

// PUT: memperbarui seluruh data withdrawal.
func (wc *WithdrawalController) Update(c fiber.Ctx) error {
	id, err := parseWithdrawalID(c.Params("id"))
	if err != nil {
		return resources.Failure(c, 400, err.Error(), nil)
	}

	var req requests.WithdrawalRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(c, 400, "Format JSON tidak valid", nil)
	}

	req.Keterangan = strings.TrimSpace(req.Keterangan)

	if err := wc.Validate.Struct(req); err != nil {
		return resources.Failure(c, 422, "Validasi withdrawal gagal", nil)
	}

	tanggal, err := time.Parse("2006-01-02", req.Tanggal)
	if err != nil {
		return resources.Failure(c, 422, "Format tanggal harus YYYY-MM-DD", nil)
	}

	tx := wc.DB.Begin()

	if tx.Error != nil {
		return resources.Failure(c, 500, "Gagal memulai transaksi database", nil)
	}

	var withdrawal models.Withdrawal

	if err := tx.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&withdrawal, id).Error; err != nil {

		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Transaksi withdrawal tidak ditemukan", nil)
		}

		return resources.Failure(c, 500, "Gagal mengambil transaksi withdrawal", nil)
	}

	if err := lockWithdrawalCustomers(tx, withdrawal.CustomerID, req.CustomerID); err != nil {
		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Nasabah tidak ditemukan", nil)
		}

		return resources.Failure(c, 500, "Gagal memeriksa nasabah", nil)
	}

	saldo, err := getCustomerBalance(tx, req.CustomerID)
	if err != nil {
		tx.Rollback()
		return resources.Failure(c, 500, "Gagal menghitung saldo nasabah", nil)
	}

	// Saldo transaksi lama dikembalikan dalam
	// perhitungan jika nasabahnya tetap sama.
	if withdrawal.CustomerID == req.CustomerID {
		saldo += withdrawal.Nominal
	}

	if req.Nominal > saldo {
		tx.Rollback()
		return resources.Failure(c, 422, "Saldo tidak mencukupi untuk penarikan", fiber.Map{
			"saldo_tersedia": saldo,
			"nominal":        req.Nominal,
		})
	}

	updates := map[string]interface{}{
		"customer_id": req.CustomerID,
		"nominal":     req.Nominal,
		"tanggal":     tanggal,
		"keterangan":  req.Keterangan,
	}

	if err := tx.Model(&withdrawal).Updates(updates).Error; err != nil {
		tx.Rollback()
		return resources.Failure(c, 500, "Gagal memperbarui transaksi withdrawal", nil)
	}

	if err := tx.Commit().Error; err != nil {
		return resources.Failure(c, 500, "Gagal menyelesaikan transaksi database", nil)
	}

	if err := wc.DB.
		Preload("Customer").
		First(&withdrawal, id).Error; err != nil {
		return resources.Failure(c, 500, "Gagal mengambil data terbaru", nil)
	}

	return resources.Success(
		c, 200, "Transaksi withdrawal berhasil diperbarui",
		withdrawal, nil,
	)
}

// PATCH: memperbarui sebagian data withdrawal.
func (wc *WithdrawalController) Patch(c fiber.Ctx) error {
	id, err := parseWithdrawalID(c.Params("id"))
	if err != nil {
		return resources.Failure(c, 400, err.Error(), nil)
	}

	var req requests.WithdrawalPatchRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(c, 400, "Format JSON tidak valid", nil)
	}

	if err := wc.Validate.Struct(req); err != nil {
		return resources.Failure(c, 422, "Validasi withdrawal gagal", nil)
	}

	if req.CustomerID == nil &&
		req.Nominal == nil &&
		req.Tanggal == nil &&
		req.Keterangan == nil {
		return resources.Failure(c, 422, "Minimal satu field harus diperbarui", nil)
	}

	tx := wc.DB.Begin()

	if tx.Error != nil {
		return resources.Failure(c, 500, "Gagal memulai transaksi database", nil)
	}

	var withdrawal models.Withdrawal

	if err := tx.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&withdrawal, id).Error; err != nil {

		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Transaksi withdrawal tidak ditemukan", nil)
		}

		return resources.Failure(c, 500, "Gagal mengambil transaksi withdrawal", nil)
	}

	newCustomerID := withdrawal.CustomerID
	newNominal := withdrawal.Nominal

	if req.CustomerID != nil {
		newCustomerID = *req.CustomerID
	}

	if req.Nominal != nil {
		newNominal = *req.Nominal
	}

	// Saldo diperiksa kembali jika nominal atau nasabah berubah.
	if req.CustomerID != nil || req.Nominal != nil {
		if err := lockWithdrawalCustomers(tx, withdrawal.CustomerID, newCustomerID); err != nil {
			tx.Rollback()

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return resources.Failure(c, 404, "Nasabah tidak ditemukan", nil)
			}

			return resources.Failure(c, 500, "Gagal memeriksa nasabah", nil)
		}

		saldo, err := getCustomerBalance(tx, newCustomerID)
		if err != nil {
			tx.Rollback()
			return resources.Failure(c, 500, "Gagal menghitung saldo nasabah", nil)
		}

		if withdrawal.CustomerID == newCustomerID {
			saldo += withdrawal.Nominal
		}

		if newNominal > saldo {
			tx.Rollback()
			return resources.Failure(c, 422, "Saldo tidak mencukupi untuk penarikan", fiber.Map{
				"saldo_tersedia": saldo,
				"nominal":        newNominal,
			})
		}
	}

	updates := map[string]interface{}{}

	if req.CustomerID != nil {
		updates["customer_id"] = newCustomerID
	}

	if req.Nominal != nil {
		updates["nominal"] = newNominal
	}

	if req.Tanggal != nil {
		tanggal, err := time.Parse("2006-01-02", *req.Tanggal)
		if err != nil {
			tx.Rollback()
			return resources.Failure(c, 422, "Format tanggal harus YYYY-MM-DD", nil)
		}

		updates["tanggal"] = tanggal
	}

	if req.Keterangan != nil {
		updates["keterangan"] = strings.TrimSpace(*req.Keterangan)
	}

	if err := tx.Model(&withdrawal).Updates(updates).Error; err != nil {
		tx.Rollback()
		return resources.Failure(c, 500, "Gagal memperbarui transaksi withdrawal", nil)
	}

	if err := tx.Commit().Error; err != nil {
		return resources.Failure(c, 500, "Gagal menyelesaikan transaksi database", nil)
	}

	if err := wc.DB.
		Preload("Customer").
		First(&withdrawal, id).Error; err != nil {
		return resources.Failure(c, 500, "Gagal mengambil data terbaru", nil)
	}

	return resources.Success(
		c, 200, "Transaksi withdrawal berhasil diperbarui",
		withdrawal, nil,
	)
}

// DELETE: menghapus transaksi withdrawal.
func (wc *WithdrawalController) Destroy(c fiber.Ctx) error {
	id, err := parseWithdrawalID(c.Params("id"))
	if err != nil {
		return resources.Failure(c, 400, err.Error(), nil)
	}

	tx := wc.DB.Begin()

	if tx.Error != nil {
		return resources.Failure(c, 500, "Gagal memulai transaksi database", nil)
	}

	var withdrawal models.Withdrawal

	if err := tx.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&withdrawal, id).Error; err != nil {

		tx.Rollback()

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Transaksi withdrawal tidak ditemukan", nil)
		}

		return resources.Failure(c, 500, "Gagal mengambil transaksi withdrawal", nil)
	}

	if err := tx.Delete(&withdrawal).Error; err != nil {
		tx.Rollback()
		return resources.Failure(c, 500, "Gagal menghapus transaksi withdrawal", nil)
	}

	if err := tx.Commit().Error; err != nil {
		return resources.Failure(c, 500, "Gagal menyelesaikan transaksi database", nil)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
