package controllers

import (
	"errors"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	mysql "github.com/go-sql-driver/mysql"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"

	"pweb2-cpmk4-H1H024007-paket7/app/models"
	"pweb2-cpmk4-H1H024007-paket7/app/requests"
	"pweb2-cpmk4-H1H024007-paket7/app/resources"
)

type WasteTypeController struct {
	DB       *gorm.DB
	Validate *validator.Validate
}

func NewWasteTypeController(db *gorm.DB) *WasteTypeController {
	return &WasteTypeController{
		DB:       db,
		Validate: validator.New(),
	}
}

// Mengubah nama field validator menjadi snake_case.
func wasteTypeValidationDetails(err error) fiber.Map {
	details := fiber.Map{}

	var validationErrors validator.ValidationErrors

	if errors.As(err, &validationErrors) {
		for _, field := range validationErrors {
			name := map[string]string{
				"Nama":       "nama",
				"Satuan":     "satuan",
				"HargaPerKg": "harga_per_kg",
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
			case "gt":
				details[name] = "Harus lebih dari " + field.Param()
			default:
				details[name] = "Nilai tidak valid"
			}
		}
	}

	return details
}

// Memeriksa ID jenis sampah.
func parseWasteTypeID(id string) (uint, error) {
	value, err := strconv.ParseUint(id, 10, 64)

	if err != nil || value == 0 {
		return 0, errors.New("ID jenis sampah tidak valid")
	}

	return uint(value), nil
}

// Memeriksa apakah nama jenis sampah sudah digunakan.
func (wc *WasteTypeController) nameExists(
	nama string,
	excludeID uint,
) (bool, error) {
	var count int64

	query := wc.DB.Model(&models.WasteType{}).
		Where("nama = ?", nama)

	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}

	err := query.Count(&count).Error

	return count > 0, err
}

// Memeriksa error duplikasi data MySQL.
func isDuplicateWasteTypeError(err error) bool {
	var mysqlErr *mysql.MySQLError

	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

// Memeriksa foreign key yang mencegah penghapusan.
func isWasteTypeForeignKeyError(err error) bool {
	var mysqlErr *mysql.MySQLError

	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1451
}

// GET /api/v1/waste-types
// Menampilkan seluruh jenis sampah.
func (wc *WasteTypeController) Index(c fiber.Ctx) error {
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

	query := wc.DB.Model(&models.WasteType{})

	// Pencarian berdasarkan nama.
	q := strings.TrimSpace(c.Query("q"))

	if q != "" {
		query = query.Where("nama LIKE ?", "%"+q+"%")
	}

	// Kolom sorting yang diperbolehkan.
	sortColumns := map[string]string{
		"nama":         "nama",
		"harga_per_kg": "harga_per_kg",
		"created_at":   "created_at",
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

	var total int64

	if err := query.Count(&total).Error; err != nil {
		return resources.Failure(
			c, 500, "Gagal menghitung data jenis sampah", nil,
		)
	}

	wasteTypes := []models.WasteType{}

	offset := (page - 1) * perPage

	if err := query.
		Order(sortColumn + " " + sortOrder).
		Limit(perPage).
		Offset(offset).
		Find(&wasteTypes).Error; err != nil {

		return resources.Failure(
			c, 500, "Gagal mengambil data jenis sampah", nil,
		)
	}

	totalPages := int(
		(total + int64(perPage) - 1) / int64(perPage),
	)

	return resources.Success(
		c, 200, "Data jenis sampah berhasil diambil",
		wasteTypes,
		fiber.Map{
			"page":        page,
			"per_page":    perPage,
			"total":       total,
			"total_pages": totalPages,
		},
	)
}

// GET /api/v1/waste-types/:id
// Menampilkan detail jenis sampah.
func (wc *WasteTypeController) Show(c fiber.Ctx) error {
	id, err := parseWasteTypeID(c.Params("id"))

	if err != nil {
		return resources.Failure(
			c, 400, err.Error(),
			fiber.Map{"code": "INVALID_ID"},
		)
	}

	var wasteType models.WasteType

	if err := wc.DB.First(&wasteType, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(
				c, 404, "Jenis sampah tidak ditemukan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal mengambil data jenis sampah", nil,
		)
	}

	return resources.Success(
		c, 200, "Detail jenis sampah berhasil diambil",
		wasteType, nil,
	)
}

// POST /api/v1/waste-types
// Menambahkan jenis sampah.
func (wc *WasteTypeController) Store(c fiber.Ctx) error {
	var req requests.WasteTypeRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(
			c, 400, "Format JSON tidak valid",
			fiber.Map{"code": "INVALID_JSON"},
		)
	}

	req.Nama = strings.TrimSpace(req.Nama)
	req.Satuan = strings.TrimSpace(req.Satuan)

	if req.Satuan == "" {
		req.Satuan = "kg"
	}

	if err := wc.Validate.Struct(req); err != nil {
		return resources.Failure(
			c, 422, "Validasi gagal",
			fiber.Map{
				"code":    "VALIDATION_ERROR",
				"details": wasteTypeValidationDetails(err),
			},
		)
	}

	exists, err := wc.nameExists(req.Nama, 0)

	if err != nil {
		return resources.Failure(
			c, 500, "Gagal memeriksa nama jenis sampah", nil,
		)
	}

	if exists {
		return resources.Failure(
			c, 409, "Nama jenis sampah sudah digunakan",
			fiber.Map{"code": "DUPLICATE_NAME"},
		)
	}

	wasteType := models.WasteType{
		Nama:       req.Nama,
		Satuan:     req.Satuan,
		HargaPerKg: req.HargaPerKg,
	}

	if err := wc.DB.Create(&wasteType).Error; err != nil {
		if isDuplicateWasteTypeError(err) {
			return resources.Failure(
				c, 409, "Nama jenis sampah sudah digunakan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal menyimpan jenis sampah", nil,
		)
	}

	return resources.Success(
		c, 201, "Jenis sampah berhasil ditambahkan",
		wasteType, nil,
	)
}

// PUT /api/v1/waste-types/:id
// Memperbarui seluruh data jenis sampah.
func (wc *WasteTypeController) Update(c fiber.Ctx) error {
	id, err := parseWasteTypeID(c.Params("id"))

	if err != nil {
		return resources.Failure(
			c, 400, err.Error(),
			fiber.Map{"code": "INVALID_ID"},
		)
	}

	var wasteType models.WasteType

	if err := wc.DB.First(&wasteType, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(
				c, 404, "Jenis sampah tidak ditemukan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal mengambil data jenis sampah", nil,
		)
	}

	var req requests.WasteTypeRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(
			c, 400, "Format JSON tidak valid",
			fiber.Map{"code": "INVALID_JSON"},
		)
	}

	req.Nama = strings.TrimSpace(req.Nama)
	req.Satuan = strings.TrimSpace(req.Satuan)

	if req.Satuan == "" {
		req.Satuan = "kg"
	}

	if err := wc.Validate.Struct(req); err != nil {
		return resources.Failure(
			c, 422, "Validasi gagal",
			fiber.Map{
				"code":    "VALIDATION_ERROR",
				"details": wasteTypeValidationDetails(err),
			},
		)
	}

	exists, err := wc.nameExists(req.Nama, id)

	if err != nil {
		return resources.Failure(
			c, 500, "Gagal memeriksa nama jenis sampah", nil,
		)
	}

	if exists {
		return resources.Failure(
			c, 409, "Nama jenis sampah sudah digunakan",
			fiber.Map{"code": "DUPLICATE_NAME"},
		)
	}

	updates := map[string]interface{}{
		"nama":         req.Nama,
		"satuan":       req.Satuan,
		"harga_per_kg": req.HargaPerKg,
	}

	if err := wc.DB.Model(&wasteType).Updates(updates).Error; err != nil {
		if isDuplicateWasteTypeError(err) {
			return resources.Failure(
				c, 409, "Nama jenis sampah sudah digunakan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal memperbarui jenis sampah", nil,
		)
	}

	if err := wc.DB.First(&wasteType, id).Error; err != nil {
		return resources.Failure(
			c, 500, "Gagal mengambil data terbaru", nil,
		)
	}

	return resources.Success(
		c, 200, "Jenis sampah berhasil diperbarui",
		wasteType, nil,
	)
}

// PATCH /api/v1/waste-types/:id
// Memperbarui sebagian data jenis sampah.
func (wc *WasteTypeController) Patch(c fiber.Ctx) error {
	id, err := parseWasteTypeID(c.Params("id"))

	if err != nil {
		return resources.Failure(
			c, 400, err.Error(),
			fiber.Map{"code": "INVALID_ID"},
		)
	}

	var wasteType models.WasteType

	if err := wc.DB.First(&wasteType, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(
				c, 404, "Jenis sampah tidak ditemukan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal mengambil data jenis sampah", nil,
		)
	}

	var req requests.WasteTypePatchRequest

	if err := c.Bind().Body(&req); err != nil {
		return resources.Failure(
			c, 400, "Format JSON tidak valid",
			fiber.Map{"code": "INVALID_JSON"},
		)
	}

	updates := map[string]interface{}{}
	details := fiber.Map{}

	if req.Nama != nil {
		value := strings.TrimSpace(*req.Nama)

		if value == "" {
			details["nama"] = "Tidak boleh kosong"
		} else {
			req.Nama = &value
			updates["nama"] = value
		}
	}

	if req.Satuan != nil {
		value := strings.TrimSpace(*req.Satuan)

		if value == "" {
			details["satuan"] = "Tidak boleh kosong"
		} else {
			req.Satuan = &value
			updates["satuan"] = value
		}
	}

	if req.HargaPerKg != nil {
		updates["harga_per_kg"] = *req.HargaPerKg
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

	if err := wc.Validate.Struct(req); err != nil {
		return resources.Failure(
			c, 422, "Validasi gagal",
			fiber.Map{
				"code":    "VALIDATION_ERROR",
				"details": wasteTypeValidationDetails(err),
			},
		)
	}

	if req.Nama != nil {
		exists, err := wc.nameExists(*req.Nama, id)

		if err != nil {
			return resources.Failure(
				c, 500, "Gagal memeriksa nama jenis sampah", nil,
			)
		}

		if exists {
			return resources.Failure(
				c, 409, "Nama jenis sampah sudah digunakan",
				fiber.Map{"code": "DUPLICATE_NAME"},
			)
		}
	}

	if err := wc.DB.Model(&wasteType).Updates(updates).Error; err != nil {
		if isDuplicateWasteTypeError(err) {
			return resources.Failure(
				c, 409, "Nama jenis sampah sudah digunakan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal memperbarui jenis sampah", nil,
		)
	}

	if err := wc.DB.First(&wasteType, id).Error; err != nil {
		return resources.Failure(
			c, 500, "Gagal mengambil data terbaru", nil,
		)
	}

	return resources.Success(
		c, 200, "Jenis sampah berhasil diperbarui",
		wasteType, nil,
	)
}

// DELETE /api/v1/waste-types/:id
// Menghapus jenis sampah jika tidak memiliki transaksi.
func (wc *WasteTypeController) Destroy(c fiber.Ctx) error {
	id, err := parseWasteTypeID(c.Params("id"))

	if err != nil {
		return resources.Failure(
			c, 400, err.Error(),
			fiber.Map{"code": "INVALID_ID"},
		)
	}

	var wasteType models.WasteType

	if err := wc.DB.First(&wasteType, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return resources.Failure(
				c, 404, "Jenis sampah tidak ditemukan", nil,
			)
		}

		return resources.Failure(
			c, 500, "Gagal mengambil data jenis sampah", nil,
		)
	}

	if err := wc.DB.Delete(&wasteType).Error; err != nil {
		if isWasteTypeForeignKeyError(err) {
			return resources.Failure(
				c, 409, "Jenis sampah masih digunakan dalam transaksi",
				fiber.Map{"code": "DATA_STILL_IN_USE"},
			)
		}

		return resources.Failure(
			c, 500, "Gagal menghapus jenis sampah", nil,
		)
	}

	return c.SendStatus(fiber.StatusNoContent)
}
