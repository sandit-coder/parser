package modules

import (
	"notification/internal/app/adapters/primary/http/routes"
	"notification/internal/app/adapters/primary/kafka_subscriber"
	"notification/internal/app/adapters/secondary/email"
	"notification/internal/app/adapters/secondary/sms"
	"notification/internal/app/application/services/notification"
	"notification/internal/pkg/kafka"

	"go.uber.org/fx"
)

var Kafka = fx.Module("kafka",
	fx.Provide(
		kafka.New,
		kafka_subscriber.New,
	),
	fx.Invoke(
		kafka_subscriber.RunKafkaConsumer,
	),
)
var Routes = fx.Module("routes",
	fx.Invoke(routes.Register))

var Services = fx.Module("services", fx.Provide(
	notification.New,
))

var Infrastructure = fx.Module("infrastructure", fx.Provide(
	sms.New,
	email.New,
))
