package controllers

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"pweb2-cpmk4-H1H024007-paket7/app/models"
	"pweb2-cpmk4-H1H024007-paket7/app/requests"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthController struct {
	DB       *gorm.DB
	Validate *validator.Validate
}

func NewAuthController(db *gorm.DB) *AuthController {
	return &AuthController{
		DB:       db,
		Validate: validator.New(),
	}
}

// REGISTER
func (a *AuthController) Register(c fiber.Ctx) error {
	var req requests.RegisterRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Format JSON tidak valid",
			"errors": fiber.Map{
				"code":    "INVALID_JSON",
				"details": nil,
			},
		})
	}

	if err := a.Validate.Struct(req); err != nil {
		return c.Status(422).JSON(fiber.Map{
			"success": false,
			"message": "Validasi gagal",
			"errors": fiber.Map{
				"code":    "VALIDATION_ERROR",
				"details": validationDetails(err),
			},
		})
	}

	name := strings.TrimSpace(req.Name)
	email := strings.ToLower(strings.TrimSpace(req.Email))

	if len(req.Password) > 72 {
		return c.Status(422).JSON(fiber.Map{
			"success": false,
			"message": "Validasi gagal",
			"errors": fiber.Map{
				"code": "VALIDATION_ERROR",
				"details": fiber.Map{
					"password": "Password maksimal 72 byte",
				},
			},
		})
	}

	var existing models.User

	err := a.DB.Where("email = ?", email).
		First(&existing).Error

	if err == nil {
		return c.Status(409).JSON(fiber.Map{
			"success": false,
			"message": "Email sudah terdaftar",
			"errors": fiber.Map{
				"code": "EMAIL_ALREADY_EXISTS",
			},
		})
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal memeriksa data pengguna",
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal mengamankan password",
		})
	}

	user := models.User{
		Name:         name,
		Email:        email,
		PasswordHash: string(hashedPassword),
	}

	if err := a.DB.Create(&user).Error; err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal menyimpan pengguna",
		})
	}

	return c.Status(201).JSON(fiber.Map{
		"success": true,
		"message": "Registrasi berhasil",
		"data": fiber.Map{
			"id":    user.ID,
			"name":  user.Name,
			"email": user.Email,
		},
	})
}

// LOGIN
func (a *AuthController) Login(c fiber.Ctx) error {
	var req requests.LoginRequest

	if err := c.Bind().Body(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"success": false,
			"message": "Format JSON tidak valid",
			"errors": fiber.Map{
				"code": "INVALID_JSON",
			},
		})
	}

	if err := a.Validate.Struct(req); err != nil {
		return c.Status(422).JSON(fiber.Map{
			"success": false,
			"message": "Validasi gagal",
			"errors": fiber.Map{
				"code":    "VALIDATION_ERROR",
				"details": validationDetails(err),
			},
		})
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	var user models.User

	if err := a.DB.Where("email = ?", email).
		First(&user).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"message": "Email atau password salah",
		})
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	)

	if err != nil {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"message": "Email atau password salah",
		})
	}

	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))

	if secret == "" {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Konfigurasi JWT_SECRET belum tersedia",
		})
	}

	hours, err := strconv.Atoi(os.Getenv("JWT_EXPIRE_HOURS"))

	if err != nil || hours <= 0 {
		hours = 24
	}

	now := time.Now()
	expiresAt := now.Add(time.Duration(hours) * time.Hour)

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"iat":     now.Unix(),
		"exp":     expiresAt.Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	signedToken, err := token.SignedString([]byte(secret))

	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"success": false,
			"message": "Gagal membuat token autentikasi",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Login berhasil",
		"data": fiber.Map{
			"access_token": signedToken,
			"token_type":   "Bearer",
			"expires_at":   expiresAt,
			"user": fiber.Map{
				"id":    user.ID,
				"name":  user.Name,
				"email": user.Email,
			},
		},
	})
}

// ME
func (a *AuthController) Me(c fiber.Ctx) error {
	userID, ok := c.Locals("userID").(uint)

	if !ok {
		return c.Status(401).JSON(fiber.Map{
			"success": false,
			"message": "Autentikasi diperlukan",
		})
	}

	var user models.User

	if err := a.DB.First(&user, userID).Error; err != nil {
		return c.Status(404).JSON(fiber.Map{
			"success": false,
			"message": "Pengguna tidak ditemukan",
		})
	}

	return c.Status(200).JSON(fiber.Map{
		"success": true,
		"message": "Data pengguna berhasil diambil",
		"data": fiber.Map{
			"id":         user.ID,
			"name":       user.Name,
			"email":      user.Email,
			"created_at": user.CreatedAt,
		},
	})
}

// Mengubah error validator menjadi pesan Bahasa Indonesia.
func validationDetails(err error) fiber.Map {
	details := fiber.Map{}

	var validationErrors validator.ValidationErrors

	if errors.As(err, &validationErrors) {
		for _, field := range validationErrors {
			name := strings.ToLower(field.Field())

			switch field.Tag() {
			case "required":
				details[name] = "Wajib diisi"
			case "email":
				details[name] = "Format email tidak valid"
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
