package middlewares

import (
	"github.com/go-redis/redis_rate/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

func Register(app *fiber.App, limiter *redis_rate.Limiter) {
	app.Use(HttpResponsesMetrics)
	app.Use(logger.New())
	app.Use(RateLimiter(limiter))
}
