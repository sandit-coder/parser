package main

import (
	"parser/internal/app/bootstrap/modules"
	"parser/internal/app/config"
	"parser/internal/pkg/fiber"
	"parser/internal/pkg/llm"
	"parser/internal/pkg/logger"
	"parser/internal/pkg/metrics"
	"parser/internal/pkg/parser_workers"
	"parser/internal/pkg/postgres"
	"parser/internal/pkg/redis"
	"parser/internal/pkg/validator"

	"go.uber.org/fx"
)

func main() {
	fx.New(
		postgres.Module,
		llm.Module,
		validator.Modules,
		metrics.Module,
		redis.Module,
		logger.Module,
		fiber.Module,
		config.Module,
		parser_workers.Module,

		modules.Parsers,
		modules.Repositories,
		modules.Services,
		modules.Middlewares,
		modules.Routes,
		modules.Handlers,
	).Run()

}
