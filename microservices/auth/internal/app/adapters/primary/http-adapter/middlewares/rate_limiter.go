package middlewares

import (
	"context"

	"github.com/go-redis/redis_rate/v10"
	"github.com/gofiber/fiber/v3"
)

// requestLimit defines the maximum number of requests per second per IP.
const requestLimit = 5

// RateLimiter returns a Fiber middleware that enforces a per-IP request rate limit
// using a Redis-backed sliding-window algorithm.
func RateLimiter(limiter *redis_rate.Limiter) fiber.Handler {
	return func(c fiber.Ctx) error {
		res, err := limiter.Allow(
			context.Background(),
			"rate_limit:"+c.IP(),
			redis_rate.PerSecond(requestLimit),
		)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}

		if res.Allowed == 0 {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "too many requests",
			})
		}

		return c.Next()
	}
}
