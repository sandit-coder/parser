package main

import (
	_ "Hog-auth/docs"
	"Hog-auth/internal/app/configs"
	"Hog-auth/internal/bootstrap/modules"
	"Hog-auth/internal/pkg/fiber"
	"Hog-auth/internal/pkg/goth_fiber"
	"Hog-auth/internal/pkg/logger"
	"Hog-auth/internal/pkg/metrics"
	"Hog-auth/internal/pkg/postgres"
	"Hog-auth/internal/pkg/redis"
	"Hog-auth/internal/pkg/validator"

	"go.uber.org/fx"
)

// @title Hog Auth API
// @version 1.0
// @description Authentication service
// @host localhost:8080
// @BasePath /
func main() {
	fx.New(
		configs.Module,
		validator.Module,
		logger.Module,
		postgres.Module,
		redis.Module,
		fiber.Module,
		goth_fiber.Module,
		metrics.Module,

		modules.Kafka,
		modules.Repositories,
		modules.Services,
		modules.Handlers,
		modules.Middlewares,
		modules.Routes,
	).Run()
}
