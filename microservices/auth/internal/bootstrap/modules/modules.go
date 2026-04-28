package modules

import (
	AuthHandlers "Hog-auth/internal/app/adapters/primary/http-adapter/handlers/auth"
	"Hog-auth/internal/app/adapters/primary/http-adapter/middlewares"
	"Hog-auth/internal/app/adapters/primary/http-adapter/routes"
	"Hog-auth/internal/app/adapters/secondary/jwt"
	"Hog-auth/internal/app/adapters/secondary/kafka-adapter/publisher"
	"Hog-auth/internal/app/adapters/secondary/repositories/refresh_session"
	"Hog-auth/internal/app/adapters/secondary/repositories/user"
	"Hog-auth/internal/app/application/services/auth"
	"Hog-auth/internal/pkg/kafka"

	"go.uber.org/fx"
)

var Kafka = fx.Module("kafka_subscriber", fx.Provide(
	kafka.New,
	publisher.New))

var Services = fx.Module("services", fx.Provide(
	auth.New,
	jwt.New))

var Repositories = fx.Module("repositories", fx.Provide(
	user.NewRepository,
	refresh_session.NewRepository,
))

var Handlers = fx.Module("kafka_handlers", fx.Provide(
	AuthHandlers.NewHandler))

var Routes = fx.Module("routes", fx.Invoke(
	routes.AppendAuth,
	routes.AppendSwagger,
	routes.AppendMetrics,
))

var Middlewares = fx.Module("middlewares", fx.Invoke(
	middlewares.Register))
