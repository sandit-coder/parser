package kafka_subscriber

import (
	"log/slog"
	"notification/internal/app/adapters/primary/kafka_subscriber/kafka_handlers"
	"notification/internal/app/application/ports"
	"notification/internal/pkg/kafka"
)

type Adapter struct {
	logger   *slog.Logger
	handlers map[string]kafka_handlers.HandlerFunc // ← вот здесь вся магия
}

func New(logger *slog.Logger, notification ports.Notification) *Adapter {
	h := kafka_handlers.New(notification)

	handlers := make(map[string]kafka_handlers.HandlerFunc)
	handlers[kafka.AuthUserLoginVerificationRequested] = h.HandleUserVerification

	return &Adapter{logger: logger, handlers: handlers}
}
