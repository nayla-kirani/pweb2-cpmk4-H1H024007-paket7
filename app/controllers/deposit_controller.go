package controllers

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"pweb2-cpmk4-H1H024007-paket7/app/models"
	"pweb2-cpmk4-H1H024007-paket7/app/requests"
	"pweb2-cpmk4-H1H024007-paket7/app/resources"
)

type DepositController struct {
	DB       *gorm.DB
	Validate *validator.Validate
}

func NewDepositController(db *gorm.DB) *DepositController {
	return &DepositController{
		DB:       db,
		Validate: validator.New(),
	}
}

// Menghitung total transaksi deposit.
func calculateDepositTotal(berat float64, harga int64) int64 {
	return int64(math.Round(berat * float64(harga)))
}

// Memeriksa ID transaksi.
func parseDepositID(id string) (uint, error) {
	value, err := strconv.ParseUint(id, 10, 64)

	if err != nil || value == 0 {
		return 0, errors.New("ID deposit tidak valid")
	}

	return uint(value), nil
}

// GET: menampilkan seluruh transaksi deposit.
func (dc *DepositController) Index(c fiber.Ctx) error {
	page, err := strconv.Atoi(c.Query("page", "1"))
	if err != nil || page < 1 {
		return resources.Failure(c, 422, "Nomor halaman tidak valid", nil)
	}

	perPage, err := strconv.Atoi(c.Query("per_page", "10"))
	if err != nil || perPage < 1 || perPage > 100 {
		return resources.Failure(c, 422, "Jumlah data harus 1 sampai 100", nil)
	}

	query := dc.DB.Model(&models.Deposit{})

	// Filter berdasarkan ID nasabah.
	customerID := strings.TrimSpace(c.Query("customer_id"))
	if customerID != "" {
		value, parseErr := strconv.ParseUint(customerID, 10, 64)
		if parseErr != nil || value == 0 {
			return resources.Failure(c, 422, "ID nasabah pada filter tidak valid", nil)
		}
		query = query.Where("customer_id = ?", value)
	}

	// Filter tanggal menggunakan format YYYY-MM-DD.
	dari := strings.TrimSpace(c.Query("dari"))
	sampai := strings.TrimSpace(c.Query("sampai"))
	var tanggalDari, tanggalSampai time.Time

	if dari != "" {
		tanggalDari, err = time.Parse("2006-01-02", dari)
		if err != nil {
			return resources.Failure(c, 422, "Format parameter dari harus YYYY-MM-DD", nil)
		}
	}

	if sampai != "" {
		tanggalSampai, err = time.Parse("2006-01-02", sampai)
		if err != nil {
			return resources.Failure(c, 422, "Format parameter sampai harus YYYY-MM-DD", nil)
		}
	}

	if dari != "" && sampai != "" && tanggalDari.After(tanggalSampai) {
		return resources.Failure(c, 422, "Tanggal dari tidak boleh melewati tanggal sampai", nil)
	}

	if dari != "" {
		query = query.Where("tanggal >= ?", tanggalDari)
	}
	if sampai != "" {
		query = query.Where("tanggal <= ?", tanggalSampai)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return resources.Failure(c, 500, "Gagal menghitung transaksi deposit", nil)
	}

	deposits := []models.Deposit{}
	offset := (page - 1) * perPage

	if err := query.
		Preload("Customer").
		Preload("WasteType").
		Order("tanggal DESC").
		Limit(perPage).
		Offset(offset).
		Find(&deposits).Error; err != nil {
		return resources.Failure(c, 500, "Gagal mengambil transaksi deposit", nil)
	}

	totalPages := int((total + int64(perPage) - 1) / int64(perPage))

	return resources.Success(
		c, 200, "Data transaksi deposit berhasil diambil",
		deposits,
		fiber.Map{
			"page":        page,
			"per_page":    perPage,
			"total":       total,
			"total_pages": totalPages,
		},
	)
}

// GET: menampilkan detail transaksi deposit.
func (dc *DepositController) Show(c fiber.Ctx) error {
	id, err := parseDepositID(c.Params("id"))
	if err != nil {
		return resources.Failure(c, 400, err.Error(), nil)
	}

	var deposit models.Deposit

	if err := dc.DB.
		Preload("Customer").
		Preload("WasteType").
		First(&deposit, id).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Transaksi deposit tidak ditemukan", nil)
		}

		return resources.Failure(c, 500, "Gagal mengambil detail deposit", nil)
	}

	return resources.Success(
		c, 200, "Detail transaksi deposit berhasil diambil",
		deposit, nil,
	)
}

// POST: menambahkan transaksi deposit.
func (dc *DepositController) Store(c fiber.Ctx) error {
	var req requests.DepositRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(c, 400, "Format JSON tidak valid", nil)
	}

	req.Keterangan = strings.TrimSpace(req.Keterangan)

	if err := dc.Validate.Struct(req); err != nil {
		return resources.Failure(c, 422, "Validasi transaksi deposit gagal", nil)
	}

	// Memastikan nasabah tersedia.
	var customer models.Customer

	if err := dc.DB.First(&customer, req.CustomerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Nasabah tidak ditemukan", nil)
		}
		return resources.Failure(c, 500, "Gagal memeriksa nasabah", nil)
	}

	// Memastikan jenis sampah tersedia.
	var wasteType models.WasteType

	if err := dc.DB.First(&wasteType, req.WasteTypeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Jenis sampah tidak ditemukan", nil)
		}
		return resources.Failure(c, 500, "Gagal memeriksa jenis sampah", nil)
	}

	if wasteType.HargaPerKg <= 0 {
		return resources.Failure(
			c,
			422,
			"Harga per kg jenis sampah harus lebih dari 0",
			nil,
		)
	}

	tanggal, err := time.Parse("2006-01-02", req.Tanggal)
	if err != nil {
		return resources.Failure(c, 422, "Format tanggal harus YYYY-MM-DD", nil)
	}

	// Harga diambil dari tabel waste_types.
	total := calculateDepositTotal(req.BeratKg, wasteType.HargaPerKg)

	deposit := models.Deposit{
		CustomerID:  req.CustomerID,
		WasteTypeID: req.WasteTypeID,
		BeratKg:     req.BeratKg,
		HargaPerKg:  wasteType.HargaPerKg,
		Total:       total,
		Tanggal:     tanggal,
		Keterangan:  req.Keterangan,
	}

	if err := dc.DB.Create(&deposit).Error; err != nil {
		return resources.Failure(c, 500, "Gagal menyimpan transaksi deposit", nil)
	}

	return resources.Success(
		c, 201, "Transaksi deposit berhasil ditambahkan",
		deposit, nil,
	)
}

// PUT: memperbarui seluruh data transaksi deposit.
func (dc *DepositController) Update(c fiber.Ctx) error {
	id, err := parseDepositID(c.Params("id"))
	if err != nil {
		return resources.Failure(c, 400, err.Error(), nil)
	}

	var deposit models.Deposit

	if err := dc.DB.First(&deposit, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Transaksi deposit tidak ditemukan", nil)
		}
		return resources.Failure(c, 500, "Gagal mengambil transaksi deposit", nil)
	}

	var req requests.DepositRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(c, 400, "Format JSON tidak valid", nil)
	}

	req.Keterangan = strings.TrimSpace(req.Keterangan)

	if err := dc.Validate.Struct(req); err != nil {
		return resources.Failure(c, 422, "Validasi transaksi deposit gagal", nil)
	}

	var customer models.Customer
	if err := dc.DB.First(&customer, req.CustomerID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Nasabah tidak ditemukan", nil)
		}
		return resources.Failure(c, 500, "Gagal memeriksa nasabah", nil)
	}

	var wasteType models.WasteType
	if err := dc.DB.First(&wasteType, req.WasteTypeID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Jenis sampah tidak ditemukan", nil)
		}
		return resources.Failure(c, 500, "Gagal memeriksa jenis sampah", nil)
	}

	if wasteType.HargaPerKg <= 0 {
		return resources.Failure(
			c,
			422,
			"Harga per kg jenis sampah harus lebih dari 0",
			nil,
		)
	}

	tanggal, err := time.Parse("2006-01-02", req.Tanggal)
	if err != nil {
		return resources.Failure(c, 422, "Format tanggal harus YYYY-MM-DD", nil)
	}

	updates := map[string]interface{}{
		"customer_id":   req.CustomerID,
		"waste_type_id": req.WasteTypeID,
		"berat_kg":      req.BeratKg,
		"harga_per_kg":  wasteType.HargaPerKg,
		"total":         calculateDepositTotal(req.BeratKg, wasteType.HargaPerKg),
		"tanggal":       tanggal,
		"keterangan":    req.Keterangan,
	}

	if err := dc.DB.Model(&deposit).Updates(updates).Error; err != nil {
		return resources.Failure(c, 500, "Gagal memperbarui transaksi deposit", nil)
	}

	if err := dc.DB.
		Preload("Customer").
		Preload("WasteType").
		First(&deposit, id).Error; err != nil {
		return resources.Failure(c, 500, "Gagal mengambil data terbaru", nil)
	}

	return resources.Success(
		c, 200, "Transaksi deposit berhasil diperbarui",
		deposit, nil,
	)
}

// PATCH: memperbarui sebagian data transaksi deposit.
func (dc *DepositController) Patch(c fiber.Ctx) error {
	id, err := parseDepositID(c.Params("id"))
	if err != nil {
		return resources.Failure(c, 400, err.Error(), nil)
	}

	var deposit models.Deposit
	if err := dc.DB.First(&deposit, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Transaksi deposit tidak ditemukan", nil)
		}
		return resources.Failure(c, 500, "Gagal mengambil transaksi deposit", nil)
	}

	var req requests.DepositPatchRequest
	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(c, 400, "Format JSON tidak valid", nil)
	}

	if err := dc.Validate.Struct(req); err != nil {
		return resources.Failure(c, 422, "Validasi transaksi deposit gagal", nil)
	}

	updates := map[string]interface{}{}

	if req.CustomerID != nil {
		var customer models.Customer
		if err := dc.DB.First(&customer, *req.CustomerID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return resources.Failure(c, 404, "Nasabah tidak ditemukan", nil)
			}
			return resources.Failure(c, 500, "Gagal memeriksa nasabah", nil)
		}
		updates["customer_id"] = customer.ID
	}

	newHarga := deposit.HargaPerKg
	newBerat := deposit.BeratKg

	if req.WasteTypeID != nil {
		var wasteType models.WasteType
		if err := dc.DB.First(&wasteType, *req.WasteTypeID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return resources.Failure(c, 404, "Jenis sampah tidak ditemukan", nil)
			}
			return resources.Failure(c, 500, "Gagal memeriksa jenis sampah", nil)
		}

		if wasteType.HargaPerKg <= 0 {
			return resources.Failure(
				c,
				422,
				"Harga per kg jenis sampah harus lebih dari 0",
				nil,
			)
		}

		newHarga = wasteType.HargaPerKg
		updates["waste_type_id"] = wasteType.ID
	}

	if req.BeratKg != nil {
		newBerat = *req.BeratKg
		updates["berat_kg"] = newBerat
	}

	// Jika jenis sampah atau berat berubah, hitung ulang harga dan total.
	if req.WasteTypeID != nil || req.BeratKg != nil {
		if newHarga <= 0 {
			return resources.Failure(
				c,
				422,
				"Harga per kg jenis sampah harus lebih dari 0",
				nil,
			)
		}

		updates["harga_per_kg"] = newHarga
		updates["total"] = calculateDepositTotal(newBerat, newHarga)
	}

	if req.Tanggal != nil {
		tanggal, err := time.Parse("2006-01-02", *req.Tanggal)
		if err != nil {
			return resources.Failure(c, 422, "Format tanggal harus YYYY-MM-DD", nil)
		}
		updates["tanggal"] = tanggal
	}

	if req.Keterangan != nil {
		updates["keterangan"] = strings.TrimSpace(*req.Keterangan)
	}

	if len(updates) == 0 {
		return resources.Failure(c, 422, "Minimal satu field harus diperbarui", nil)
	}

	// Perbarui langsung tabel deposits berdasarkan ID transaksi.
	result := dc.DB.Table("deposits").
		Where("id = ?", id).
		Updates(updates)

	if result.Error != nil {
		return resources.Failure(c, 500, "Gagal memperbarui transaksi deposit", nil)
	}

	// Ambil ulang data dari database agar respons berisi nilai terbaru.
	var updatedDeposit models.Deposit
	if err := dc.DB.
		Preload("Customer").
		Preload("WasteType").
		First(&updatedDeposit, id).Error; err != nil {
		return resources.Failure(c, 500, "Gagal mengambil data terbaru", nil)
	}

	return resources.Success(
		c,
		200,
		"Transaksi deposit berhasil diperbarui",
		updatedDeposit,
		nil,
	)
}

// DELETE: menghapus transaksi deposit.
func (dc *DepositController) Destroy(c fiber.Ctx) error {
	id, err := parseDepositID(c.Params("id"))
	if err != nil {
		return resources.Failure(c, 400, err.Error(), nil)
	}

	var deposit models.Deposit

	if err := dc.DB.First(&deposit, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(c, 404, "Transaksi deposit tidak ditemukan", nil)
		}
		return resources.Failure(c, 500, "Gagal mengambil transaksi deposit", nil)
	}

	if err := dc.DB.Delete(&deposit).Error; err != nil {
		return resources.Failure(c, 500, "Gagal menghapus transaksi deposit", nil)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
