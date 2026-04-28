package ports

import (
	"context"
	"notification/internal/app/application/dto"
)

type Notification interface {
	SmsSend(ctx context.Context, dto *dto.Notification) (err error)
	EmailSend(ctx context.Context, dto *dto.Notification) (err error)
}
