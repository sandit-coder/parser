package kafka_handlers

import (
	"context"
	"encoding/json"
	"notification/internal/app/application/dto"
	"notification/internal/app/domain/events"

	"github.com/twmb/franz-go/pkg/kgo"
)

func (h *Handler) HandleUserVerification(ctx context.Context, r *kgo.Record) error {
	var evt *events.UserVerificationRequested

	if err := json.Unmarshal(r.Value, &evt); err != nil {
		return err
	}

	notification := &dto.Notification{
		Message:    evt.Code,
		Credential: evt.Credential,
	}

	switch evt.VerificationType {
	case "phone":
		return h.service.SmsSend(ctx, notification)
	default:
		return h.service.EmailSend(ctx, notification)
	}
}
