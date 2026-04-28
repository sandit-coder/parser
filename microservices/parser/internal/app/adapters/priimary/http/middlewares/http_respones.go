package middlewares

import (
	"parser/internal/pkg/metrics"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
)

func HttpResponsesMetrics(c fiber.Ctx) error {
	start := time.Now()
	err := c.Next()

	status := strconv.Itoa(c.Response().StatusCode())
	metrics.HttpRequestsTotal.WithLabelValues(c.Method(), c.Path(), status).Inc()
	metrics.HttpRequestDuration.WithLabelValues(c.Method(), c.Path()).Observe(time.Since(start).Seconds())

	return err

}
