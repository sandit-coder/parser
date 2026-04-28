package main

import (
	"notification/internal/app/configs"
	"notification/internal/bootstrap/modules"
	"notification/internal/pkg/fiber"
	"notification/internal/pkg/metrics"
	"notification/internal/pkg/slog"

	"go.uber.org/fx"
)

// @title Notification API
// @version 1.0
// @description Notification microservice — sends email and SMS verification codes consumed from Kafka.
// @host localhost:8081
// @BasePath /
func main() {
	fx.New(
		configs.ModuleConfig,
		slog.Module,
		fiber.Module,
		metrics.Module,
		modules.Infrastructure,
		modules.Services,
		modules.Kafka,
		modules.Routes,
	).Run()
}
