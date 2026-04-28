package notification

import (
	"log/slog"
	"notification/internal/app/application/ports"
)

type Service struct {
	logger *slog.Logger
	SMS    ports.SMS
	Email  ports.Email
}

func New(logger *slog.Logger, SMS ports.SMS, Email ports.Email) ports.Notification {
	return &Service{logger: logger, SMS: SMS, Email: Email}
}
