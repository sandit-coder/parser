package routes

import (
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"

	fiberSwagger "github.com/swaggo/http-swagger"
)

func AppendSwagger(app *fiber.App) {
	app.Get("/swagger/*", adaptor.HTTPHandler(fiberSwagger.WrapHandler))
}
