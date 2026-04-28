package middlewares

import (
	"context"
	"fmt"

	"github.com/go-redis/redis_rate/v10"
	"github.com/gofiber/fiber/v3"
)

const requestLimit = 8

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

		fmt.Printf("IP=%s Allowed=%d Remaining=%d RetryAfter=%v\n",
			c.IP(), res.Allowed, res.Remaining, res.RetryAfter)

		if res.Allowed == 0 {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "too many requests",
			})
		}

		return c.Next()
	}
}
