package configs

import (
	"Hog-auth/internal/app/adapters/secondary/jwt"
	"Hog-auth/internal/pkg/fiber"
	"Hog-auth/internal/pkg/kafka"
	"Hog-auth/internal/pkg/postgres"
	"Hog-auth/internal/pkg/redis"

	"go.uber.org/fx"
)

var Module = fx.Module("configs",
	fx.Provide(
		Load,
		Redis,
		Postgres,
		Fiber,
		Jwt,
		Kafka,
		OauthConfigs,
	),
)

func Redis(full Config) redis.Config {
	return full.Infrastructure.Databases.Redis
}

func Postgres(full Config) postgres.Config {
	return full.Infrastructure.Databases.Postgres
}

func Jwt(full Config) jwt.Config {
	return full.Infrastructure.Jwt
}

func Fiber(full Config) fiber.Config {
	return full.Adapter.Primary.Fiber
}

func Kafka(full Config) kafka.Config {
	return full.Adapter.Secondary.KafkaClient
}

func OauthConfigs(full Config) Oauth {
	return full.Oauth
}

func VkOauth(full Config) VkOAuth {
	return full.Oauth.Vk
}
