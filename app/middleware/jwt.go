package middleware

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

func RequireJWT() fiber.Handler {
	return func(c fiber.Ctx) error {

		// Mengambil token dari Authorization Header.
		authHeader := strings.TrimSpace(
			c.Get("Authorization"),
		)

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") ||
			strings.TrimSpace(parts[1]) == "" {

			return unauthorized(c)
		}

		// Mengambil JWT secret dari environment.
		secret := strings.TrimSpace(
			os.Getenv("JWT_SECRET"),
		)

		if secret == "" {
			return c.Status(
				fiber.StatusInternalServerError,
			).JSON(fiber.Map{
				"success": false,
				"message": "Konfigurasi JWT_SECRET belum tersedia",
				"errors": fiber.Map{
					"code": "JWT_CONFIGURATION_ERROR",
				},
			})
		}

		// Memeriksa token JWT.
		token, err := jwt.Parse(
			strings.TrimSpace(parts[1]),
			func(token *jwt.Token) (interface{}, error) {

				// Hanya menerima algoritma HS256.
				if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
					return nil, fmt.Errorf(
						"algoritma JWT tidak diizinkan",
					)
				}

				return []byte(secret), nil
			},
			jwt.WithValidMethods(
				[]string{
					jwt.SigningMethodHS256.Alg(),
				},
			),
		)

		if err != nil || token == nil || !token.Valid {
			return unauthorized(c)
		}

		// Mengambil claims dari token.
		claims, ok := token.Claims.(jwt.MapClaims)

		if !ok {
			return unauthorized(c)
		}

		// Mengambil ID pengguna.
		rawUserID, exists := claims["user_id"]

		if !exists {
			return unauthorized(c)
		}

		userID, err := strconv.ParseUint(
			fmt.Sprint(rawUserID),
			10,
			64,
		)

		if err != nil || userID == 0 {
			return unauthorized(c)
		}

		// Menyimpan identitas pengguna untuk controller.
		c.Locals("userID", uint(userID))

		if email, ok := claims["email"].(string); ok {
			c.Locals("userEmail", email)
		}

		// Melanjutkan request ke handler berikutnya.
		return c.Next()
	}
}

// Respons ketika autentikasi gagal.
func unauthorized(c fiber.Ctx) error {
	return c.Status(
		fiber.StatusUnauthorized,
	).JSON(fiber.Map{
		"success": false,
		"message": "Token tidak valid atau telah kedaluwarsa",
		"errors": fiber.Map{
			"code": "UNAUTHORIZED",
		},
	})
}
