package configs

import (
	"notification/internal/app/adapters/secondary/email"
	"notification/internal/app/adapters/secondary/sms"
	"notification/internal/pkg/kafka"
)

type Adapters struct {
	Primary   Primary   `koanf:"primary"`
	Secondary Secondary `koanf:"secondary"`
}

type Primary struct {
}

type Secondary struct {
	Email        email.Config `koanf:"email"`
	SMS          sms.Config   `koanf:"sms"`
	KafkaAdapter kafka.Config `koanf:"kafka"`
}
