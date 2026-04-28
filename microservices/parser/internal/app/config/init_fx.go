package config

import (
	"parser/internal/pkg/fiber"
	"parser/internal/pkg/llm"
	"parser/internal/pkg/parser_workers"
	"parser/internal/pkg/postgres"
	"parser/internal/pkg/redis"

	"go.uber.org/fx"
)

var Module = fx.Module("config",
	fx.Provide(
		Load,
		FiberConfig,
		LLMConfig,
		PostgresConfig,
		RedisConfig,
		WorkersConfig,
	),
)

func FiberConfig(c Config) fiber.Config {
	return c.Adapters.Secondary.Fiber
}

func LLMConfig(c Config) llm.Config {
	return c.Adapters.Secondary.LLM
}

func PostgresConfig(c Config) postgres.Config {
	return c.Adapters.Secondary.Postgres
}

func RedisConfig(c Config) redis.Config {
	return c.Adapters.Secondary.Redis
}

func WorkersConfig(c Config) parser_workers.SchedulerConfig {
	return c.Scheduler
}
