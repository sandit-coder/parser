package kafka_handlers

import (
	"context"
	"notification/internal/app/application/ports"

	"github.com/twmb/franz-go/pkg/kgo"
)

type HandlerFunc = func(context.Context, *kgo.Record) error

type Handler struct {
	service ports.Notification
}

func New(service ports.Notification) *Handler {
	return &Handler{service: service}
}
