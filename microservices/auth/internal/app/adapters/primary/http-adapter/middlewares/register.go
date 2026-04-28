package middlewares

import (
	"github.com/go-redis/redis_rate/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

func Register(app *fiber.App, rateLimit *redis_rate.Limiter) {
	app.Use(HttpMetrics)
	app.Use(logger.New())
	app.Use(RateLimiter(rateLimit))
}
