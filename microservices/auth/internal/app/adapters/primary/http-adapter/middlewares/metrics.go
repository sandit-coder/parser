package middlewares

import (
	"Hog-auth/internal/pkg/metrics"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
)

// HttpMetrics is a Fiber middleware that records Prometheus metrics for every request:
//   - http_requests_total   — counter labelled by method, path, status code
//   - http_request_duration_seconds — histogram labelled by method, path
//
// The /metrics endpoint itself is excluded to avoid self-referential noise.
func HttpMetrics(c fiber.Ctx) error {
	// Do not instrument the metrics scrape endpoint itself.
	if c.Path() == "/metrics" {
		return c.Next()
	}

	start := time.Now()
	method := c.Method()
	path := c.Path()

	err := c.Next()

	status := strconv.Itoa(c.Response().StatusCode())
	duration := time.Since(start).Seconds()

	metrics.HttpRequestsTotal.WithLabelValues(method, path, status).Inc()
	metrics.HttpRequestDuration.WithLabelValues(method, path).Observe(duration)

	return err
}
