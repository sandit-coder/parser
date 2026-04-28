package configs

import (
	"notification/internal/app/adapters/secondary/email"
	"notification/internal/app/adapters/secondary/sms"
	"notification/internal/pkg/kafka"

	"go.uber.org/fx"
)

var ModuleConfig = fx.Module("configs", fx.Provide(
	Load,
	Kafka,
	Sms,
	Email,
))

func Kafka(full Config) kafka.Config { return full.Adapters.Secondary.KafkaAdapter }
func Sms(full Config) sms.Config     { return full.Adapters.Secondary.SMS }
func Email(full Config) email.Config { return full.Adapters.Secondary.Email }
