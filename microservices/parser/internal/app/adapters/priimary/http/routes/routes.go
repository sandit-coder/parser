package routes

import (
	vacancyhandler "parser/internal/app/adapters/priimary/http/handlers/vacancies"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/adaptor"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func Register(app *fiber.App, vacancies *vacancyhandler.Handler) {
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))

	api := app.Group("/api/v1")
	api.Get("/vacancies", vacancies.Get)
}
