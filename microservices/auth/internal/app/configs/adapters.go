package configs

import (
	"Hog-auth/internal/pkg/fiber"
	"Hog-auth/internal/pkg/kafka"
)

type Adapters struct {
	Primary   Primary   `koanf:"primary"`
	Secondary Secondary `koanf:"secondary"`
}

type Primary struct {
	Fiber fiber.Config `koanf:"fiber"`
}

type Secondary struct {
	KafkaClient kafka.Config `koanf:"kafka-client"`
}
