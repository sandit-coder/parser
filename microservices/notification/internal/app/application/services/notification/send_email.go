package notification

import (
	"context"
	"notification/internal/app/application/dto"
	"notification/internal/app/domain/vo"
	"notification/internal/pkg/metrics"
)

func (s *Service) EmailSend(ctx context.Context, notification *dto.Notification) error {
	email, err := vo.NewEmail(notification.Credential)
	if err != nil {
		return err
	}

	if err := s.Email.Send(email.Value, notification.Message); err != nil {
		metrics.NotificationsFailed.WithLabelValues("email").Inc()
		return err
	}

	metrics.NotificationsSent.WithLabelValues("email").Inc()
	return nil
}
