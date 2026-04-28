package errors_handler

import "github.com/gofiber/fiber/v3"

func ErrorResponse(err error) fiber.Map {
	return fiber.Map{
		"error": err.Error(),
	}
}
