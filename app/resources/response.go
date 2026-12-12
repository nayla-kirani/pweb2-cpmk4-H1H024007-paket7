package resources

import "github.com/gofiber/fiber/v3"

// Success digunakan untuk mengirim respons berhasil.
func Success(
	c fiber.Ctx,
	status int,
	message string,
	data any,
	meta fiber.Map,
) error {

	response := fiber.Map{
		"success": true,
		"message": message,
	}

	if data != nil {
		response["data"] = data
	}

	if meta != nil {
		response["meta"] = meta
	}

	return c.Status(status).JSON(response)
}

// Failure digunakan untuk mengirim respons gagal.
func Failure(
	c fiber.Ctx,
	status int,
	message string,
	details any,
) error {

	response := fiber.Map{
		"success": false,
		"message": message,
	}

	if details != nil {
		response["errors"] = details
	}

	return c.Status(status).JSON(response)
}
