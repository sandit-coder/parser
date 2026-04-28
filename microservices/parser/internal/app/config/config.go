package config

import (
	"parser/internal/pkg/fiber"
	"parser/internal/pkg/llm"
	"parser/internal/pkg/parser_workers"
	"parser/internal/pkg/postgres"
	"parser/internal/pkg/redis"
)

type Config struct {
	Adapters  Adapters                       `koanf:"adapters"`
	Scheduler parser_workers.SchedulerConfig `koanf:"parser_workers"`
}

type Adapters struct {
	Primary   Primary   `koanf:"primary"`
	Secondary Secondary `koanf:"secondary"`
}

type Primary struct{}

type Secondary struct {
	Fiber    fiber.Config    `koanf:"http"`
	LLM      llm.Config      `koanf:"llm"`
	Postgres postgres.Config `koanf:"postgres"`
	Redis    redis.Config    `koanf:"redis"`
}
