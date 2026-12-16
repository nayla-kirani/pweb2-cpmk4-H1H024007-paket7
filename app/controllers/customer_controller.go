package controllers

import (
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	mysql "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"pweb2-cpmk4-H1H024007-paket7/app/models"
	"pweb2-cpmk4-H1H024007-paket7/app/requests"
	"pweb2-cpmk4-H1H024007-paket7/app/resources"
)

type CustomerController struct {
	DB       *gorm.DB
	Validate *validator.Validate
}

func NewCustomerController(db *gorm.DB) *CustomerController {
	return &CustomerController{
		DB:       db,
		Validate: validator.New(),
	}
}

// Mengubah nama field validator menjadi snake_case.
func customerValidationDetails(err error) fiber.Map {
	details := fiber.Map{}

	var validationErrors validator.ValidationErrors

	if errors.As(err, &validationErrors) {
		for _, field := range validationErrors {
			name := map[string]string{
				"NoRekening": "no_rekening",
				"Nama":       "nama",
				"Alamat":     "alamat",
				"NoHP":       "no_hp",
			}[field.Field()]

			if name == "" {
				name = strings.ToLower(field.Field())
			}

			switch field.Tag() {
			case "required":
				details[name] = "Wajib diisi"
			case "min":
				details[name] = "Minimal " + field.Param() + " karakter"
			case "max":
				details[name] = "Maksimal " + field.Param() + " karakter"
			default:
				details[name] = "Nilai tidak valid"
			}
		}
	}

	return details
}

func (cc *CustomerController) rekeningExists(
	noRekening string,
	excludeID uint,
) (bool, error) {
	var count int64

	query := cc.DB.Model(&models.Customer{}).
		Where("no_rekening = ?", noRekening)

	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}

	err := query.Count(&count).Error

	return count > 0, err
}

func parseCustomerID(id string) (uint, error) {
	value, err := strconv.ParseUint(id, 10, 64)

	if err != nil || value == 0 {
		return 0, errors.New("ID nasabah tidak valid")
	}

	return uint(value), nil
}

func isDuplicateCustomerError(err error) bool {
	var mysqlErr *mysql.MySQLError

	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

func isCustomerForeignKeyError(err error) bool {
	var mysqlErr *mysql.MySQLError

	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1451
}

// GET /api/v1/customers
// Menampilkan nasabah dengan pencarian, filter,
// sorting, dan pagination.
func (cc *CustomerController) Index(c fiber.Ctx) error {
	page, err := strconv.Atoi(c.Query("page", "1"))

	if err != nil || page < 1 {
		return resources.Failure(
			c, 422, "Nomor halaman tidak valid",
			fiber.Map{"code": "VALIDATION_ERROR"},
		)
	}

	perPage, err := strconv.Atoi(c.Query("per_page", "10"))

	if err != nil || perPage < 1 || perPage > 100 {
		return resources.Failure(
			c, 422, "Jumlah data per halaman harus 1 sampai 100",
			fiber.Map{"code": "VALIDATION_ERROR"},
		)
	}

	query := cc.DB.Model(&models.Customer{})

	// Pencarian nama, nomor rekening, dan nomor HP.
	q := strings.TrimSpace(c.Query("q"))

	if q != "" {
		keyword := "%" + q + "%"

		query = query.Where(
			"nama LIKE ? OR no_rekening LIKE ? OR no_hp LIKE ?",
			keyword, keyword, keyword,
		)
	}

	// Filter berdasarkan nomor rekening.
	noRekening := strings.TrimSpace(c.Query("no_rekening"))

	if noRekening != "" {
		query = query.Where("no_rekening = ?", noRekening)
	}

	// Whitelist kolom sorting.
	sortColumns := map[string]string{
		"nama":        "nama",
		"no_rekening": "no_rekening",
		"created_at":  "created_at",
	}

	sortBy := c.Query("sort", "created_at")
	sortColumn, valid := sortColumns[sortBy]

	if !valid {
		return resources.Failure(
			c, 422, "Kolom pengurutan tidak valid",
			fiber.Map{"code": "VALIDATION_ERROR"},
		)
	}

	sortOrder := strings.ToLower(c.Query("order", "desc"))

	if sortOrder != "asc" && sortOrder != "desc" {
		return resources.Failure(
			c, 422, "Urutan harus asc atau desc",
			fiber.Map{"code": "VALIDATION_ERROR"},
		)
	}

	// Menghitung seluruh data sesuai filter.
	var total int64

	if err := query.Count(&total).Error; err != nil {
		return resources.Failure(
			c, 500, "Gagal menghitung data nasabah", nil,
		)
	}

	// Mengambil data sesuai pagination.
	customers := []models.Customer{}

	offset := (page - 1) * perPage

	if err := query.
		Order(sortColumn + " " + sortOrder).
		Limit(perPage).
		Offset(offset).
		Find(&customers).Error; err != nil {

		return resources.Failure(
			c, 500, "Gagal mengambil data nasabah", nil,
		)
	}

	totalPages := int(
		(total + int64(perPage) - 1) / int64(perPage),
	)

	return resources.Success(
		c,
		200,
		"Data nasabah berhasil diambil",
		customers,
		fiber.Map{
			"page":        page,
			"per_page":    perPage,
			"total":       total,
			"total_pages": totalPages,
		},
	)
}

// GET /api/v1/customers/:id
// Menampilkan detail satu nasabah.
func (cc *CustomerController) Show(c fiber.Ctx) error {
	id, err := parseCustomerID(c.Params("id"))

	if err != nil {
		return resources.Failure(
			c, 400, err.Error(),
			fiber.Map{"code": "INVALID_ID"},
		)
	}

	var customer models.Customer

	if err := cc.DB.First(&customer, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(
				c, 404, "Nasabah tidak ditemukan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal mengambil data nasabah", nil,
		)
	}

	saldo, err := getCustomerBalance(cc.DB, customer.ID)
	if err != nil {
		return resources.Failure(
			c, 500, "Gagal menghitung saldo nasabah", nil,
		)
	}

	detail := struct {
		models.Customer
		Saldo int64 `json:"saldo"`
	}{
		Customer: customer,
		Saldo:    saldo,
	}

	return resources.Success(
		c, 200, "Detail nasabah berhasil diambil",
		detail, nil,
	)
}

// POST /api/v1/customers
// Menambahkan nasabah baru.
func (cc *CustomerController) Store(c fiber.Ctx) error {
	var req requests.CustomerRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(
			c, 400, "Format JSON tidak valid",
			fiber.Map{"code": "INVALID_JSON"},
		)
	}

	req.NoRekening = strings.TrimSpace(req.NoRekening)
	req.Nama = strings.TrimSpace(req.Nama)
	req.Alamat = strings.TrimSpace(req.Alamat)
	req.NoHP = strings.TrimSpace(req.NoHP)

	if err := cc.Validate.Struct(req); err != nil {
		return resources.Failure(
			c, 422, "Validasi gagal",
			fiber.Map{
				"code":    "VALIDATION_ERROR",
				"details": customerValidationDetails(err),
			},
		)
	}

	exists, err := cc.rekeningExists(req.NoRekening, 0)

	if err != nil {
		return resources.Failure(
			c, 500, "Gagal memeriksa nomor rekening", nil,
		)
	}

	if exists {
		return resources.Failure(
			c, 409, "Nomor rekening sudah digunakan",
			fiber.Map{"code": "DUPLICATE_REKENING"},
		)
	}

	customer := models.Customer{
		NoRekening: req.NoRekening,
		Nama:       req.Nama,
		Alamat:     req.Alamat,
		NoHP:       req.NoHP,
	}

	if err := cc.DB.Create(&customer).Error; err != nil {
		if isDuplicateCustomerError(err) {
			return resources.Failure(
				c, 409, "Nomor rekening sudah digunakan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal menyimpan data nasabah", nil,
		)
	}

	return resources.Success(
		c, 201, "Nasabah berhasil ditambahkan",
		customer, nil,
	)
}

// PUT /api/v1/customers/:id
// Memperbarui seluruh data nasabah.
func (cc *CustomerController) Update(c fiber.Ctx) error {
	id, err := parseCustomerID(c.Params("id"))

	if err != nil {
		return resources.Failure(
			c, 400, err.Error(),
			fiber.Map{"code": "INVALID_ID"},
		)
	}

	var customer models.Customer

	if err := cc.DB.First(&customer, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(
				c, 404, "Nasabah tidak ditemukan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal mengambil data nasabah", nil,
		)
	}

	var req requests.CustomerRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(
			c, 400, "Format JSON tidak valid",
			fiber.Map{"code": "INVALID_JSON"},
		)
	}

	req.NoRekening = strings.TrimSpace(req.NoRekening)
	req.Nama = strings.TrimSpace(req.Nama)
	req.Alamat = strings.TrimSpace(req.Alamat)
	req.NoHP = strings.TrimSpace(req.NoHP)

	if err := cc.Validate.Struct(req); err != nil {
		return resources.Failure(
			c, 422, "Validasi gagal",
			fiber.Map{
				"code":    "VALIDATION_ERROR",
				"details": customerValidationDetails(err),
			},
		)
	}

	exists, err := cc.rekeningExists(req.NoRekening, id)

	if err != nil {
		return resources.Failure(
			c, 500, "Gagal memeriksa nomor rekening", nil,
		)
	}

	if exists {
		return resources.Failure(
			c, 409, "Nomor rekening sudah digunakan",
			fiber.Map{"code": "DUPLICATE_REKENING"},
		)
	}

	updates := map[string]interface{}{
		"no_rekening": req.NoRekening,
		"nama":        req.Nama,
		"alamat":      req.Alamat,
		"no_hp":       req.NoHP,
	}

	if err := cc.DB.Model(&customer).Updates(updates).Error; err != nil {
		if isDuplicateCustomerError(err) {
			return resources.Failure(
				c, 409, "Nomor rekening sudah digunakan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal memperbarui data nasabah", nil,
		)
	}

	if err := cc.DB.First(&customer, id).Error; err != nil {
		return resources.Failure(
			c, 500, "Gagal mengambil data terbaru", nil,
		)
	}

	return resources.Success(
		c, 200, "Data nasabah berhasil diperbarui",
		customer, nil,
	)
}

// PATCH /api/v1/customers/:id
// Memperbarui sebagian data nasabah.
func (cc *CustomerController) Patch(c fiber.Ctx) error {
	id, err := parseCustomerID(c.Params("id"))

	if err != nil {
		return resources.Failure(
			c, 400, err.Error(),
			fiber.Map{"code": "INVALID_ID"},
		)
	}

	var customer models.Customer

	if err := cc.DB.First(&customer, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(
				c, 404, "Nasabah tidak ditemukan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal mengambil data nasabah", nil,
		)
	}

	var req requests.CustomerPatchRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(
			c, 400, "Format JSON tidak valid",
			fiber.Map{"code": "INVALID_JSON"},
		)
	}

	updates := map[string]interface{}{}
	details := fiber.Map{}

	if req.NoRekening != nil {
		value := strings.TrimSpace(*req.NoRekening)

		if value == "" {
			details["no_rekening"] = "Tidak boleh kosong"
		} else {
			req.NoRekening = &value
			updates["no_rekening"] = value
		}
	}

	if req.Nama != nil {
		value := strings.TrimSpace(*req.Nama)

		if value == "" {
			details["nama"] = "Tidak boleh kosong"
		} else {
			req.Nama = &value
			updates["nama"] = value
		}
	}

	if req.Alamat != nil {
		value := strings.TrimSpace(*req.Alamat)
		req.Alamat = &value
		updates["alamat"] = value
	}

	if req.NoHP != nil {
		value := strings.TrimSpace(*req.NoHP)

		if value == "" {
			details["no_hp"] = "Tidak boleh kosong"
		} else {
			req.NoHP = &value
			updates["no_hp"] = value
		}
	}

	if len(updates) == 0 && len(details) == 0 {
		details["body"] = "Minimal satu field harus diperbarui"
	}

	if len(details) > 0 {
		return resources.Failure(
			c, 422, "Validasi gagal",
			fiber.Map{
				"code":    "VALIDATION_ERROR",
				"details": details,
			},
		)
	}

	if err := cc.Validate.Struct(req); err != nil {
		return resources.Failure(
			c, 422, "Validasi gagal",
			fiber.Map{
				"code":    "VALIDATION_ERROR",
				"details": customerValidationDetails(err),
			},
		)
	}

	if req.NoRekening != nil {
		exists, err := cc.rekeningExists(*req.NoRekening, id)

		if err != nil {
			return resources.Failure(
				c, 500, "Gagal memeriksa nomor rekening", nil,
			)
		}

		if exists {
			return resources.Failure(
				c, 409, "Nomor rekening sudah digunakan",
				fiber.Map{"code": "DUPLICATE_REKENING"},
			)
		}
	}

	if err := cc.DB.Model(&customer).Updates(updates).Error; err != nil {
		if isDuplicateCustomerError(err) {
			return resources.Failure(
				c, 409, "Nomor rekening sudah digunakan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal memperbarui data nasabah", nil,
		)
	}

	if err := cc.DB.First(&customer, id).Error; err != nil {
		return resources.Failure(
			c, 500, "Gagal mengambil data terbaru", nil,
		)
	}

	return resources.Success(
		c, 200, "Data nasabah berhasil diperbarui",
		customer, nil,
	)
}

// DELETE /api/v1/customers/:id
// Menghapus nasabah jika tidak memiliki transaksi.
func (cc *CustomerController) Destroy(c fiber.Ctx) error {
	id, err := parseCustomerID(c.Params("id"))

	if err != nil {
		return resources.Failure(
			c, 400, err.Error(),
			fiber.Map{"code": "INVALID_ID"},
		)
	}

	var customer models.Customer

	if err := cc.DB.First(&customer, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(
				c, 404, "Nasabah tidak ditemukan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal mengambil data nasabah", nil,
		)
	}

	if err := cc.DB.Delete(&customer).Error; err != nil {
		if isCustomerForeignKeyError(err) {
			return resources.Failure(
				c, 409, "Data masih dipakai",
				fiber.Map{"code": "DATA_STILL_IN_USE"},
			)
		}

		return resources.Failure(
			c, 500, "Gagal menghapus data nasabah", nil,
		)
	}

	return c.SendStatus(fiber.StatusNoContent)
}

// ==========================================
// CUSTOMER MUTATIONS
// ==========================================

// Struktur data riwayat mutasi nasabah.
type CustomerMutation struct {
	ID         uint      `json:"id"`
	Jenis      string    `json:"jenis_transaksi"`
	Tanggal    time.Time `json:"tanggal"`
	Keterangan string    `json:"keterangan"`
	Debit      int64     `json:"debit"`
	Kredit     int64     `json:"kredit"`
	Saldo      int64     `json:"saldo"`

	createdAt time.Time
}

// GET /api/v1/customers/:id/mutations
// Menampilkan riwayat deposit, penarikan,
// dan saldo berjalan nasabah.
func (cc *CustomerController) Mutations(c fiber.Ctx) error {
	id, err := parseCustomerID(c.Params("id"))

	if err != nil {
		return resources.Failure(
			c, 400, err.Error(),
			fiber.Map{"code": "INVALID_ID"},
		)
	}

	// Memastikan nasabah tersedia.
	var customer models.Customer

	if err := cc.DB.First(&customer, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(
				c, 404, "Nasabah tidak ditemukan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal mengambil data nasabah", nil,
		)
	}

	// Validasi pagination.
	page, err := strconv.Atoi(c.Query("page", "1"))

	if err != nil || page < 1 {
		return resources.Failure(
			c, 422, "Nomor halaman tidak valid", nil,
		)
	}

	perPage, err := strconv.Atoi(c.Query("per_page", "10"))

	if err != nil || perPage < 1 || perPage > 100 {
		return resources.Failure(
			c, 422, "Jumlah data harus 1 sampai 100", nil,
		)
	}

	// Mengambil seluruh transaksi deposit.
	var deposits []models.Deposit

	if err := cc.DB.
		Where("customer_id = ?", id).
		Find(&deposits).Error; err != nil {

		return resources.Failure(
			c, 500, "Gagal mengambil data deposit", nil,
		)
	}

	// Mengambil seluruh transaksi penarikan.
	var withdrawals []models.Withdrawal

	if err := cc.DB.
		Where("customer_id = ?", id).
		Find(&withdrawals).Error; err != nil {

		return resources.Failure(
			c, 500, "Gagal mengambil data penarikan", nil,
		)
	}

	// Menggabungkan transaksi deposit dan penarikan.
	mutations := make(
		[]CustomerMutation,
		0,
		len(deposits)+len(withdrawals),
	)

	for _, deposit := range deposits {
		mutations = append(mutations, CustomerMutation{
			ID:         deposit.ID,
			Jenis:      "deposit",
			Tanggal:    deposit.Tanggal,
			Keterangan: deposit.Keterangan,
			Kredit:     deposit.Total,
			createdAt:  deposit.CreatedAt,
		})
	}

	for _, withdrawal := range withdrawals {
		mutations = append(mutations, CustomerMutation{
			ID:         withdrawal.ID,
			Jenis:      "withdrawal",
			Tanggal:    withdrawal.Tanggal,
			Keterangan: withdrawal.Keterangan,
			Debit:      withdrawal.Nominal,
			createdAt:  withdrawal.CreatedAt,
		})
	}

	// Mengurutkan transaksi dari yang paling lama.
	sort.SliceStable(mutations, func(i, j int) bool {
		if !mutations[i].Tanggal.Equal(mutations[j].Tanggal) {
			return mutations[i].Tanggal.Before(mutations[j].Tanggal)
		}

		return mutations[i].createdAt.Before(mutations[j].createdAt)
	})

	// Menghitung saldo berjalan.
	var saldoAkhir int64

	for i := range mutations {
		saldoAkhir += mutations[i].Kredit - mutations[i].Debit
		mutations[i].Saldo = saldoAkhir
	}

	// Menampilkan transaksi terbaru terlebih dahulu.
	for i, j := 0, len(mutations)-1; i < j; i, j = i+1, j-1 {
		mutations[i], mutations[j] = mutations[j], mutations[i]
	}

	// Pagination.
	total := len(mutations)
	totalPages := (total + perPage - 1) / perPage
	start := (page - 1) * perPage

	result := []CustomerMutation{}

	if start < total {
		end := start + perPage

		if end > total {
			end = total
		}

		result = mutations[start:end]
	}

	return resources.Success(
		c,
		200,
		"Riwayat mutasi nasabah berhasil diambil",
		result,
		fiber.Map{
			"page":        page,
			"per_page":    perPage,
			"total":       total,
			"total_pages": totalPages,
			"saldo_akhir": saldoAkhir,
		},
	)
}
