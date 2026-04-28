package notification

import (
	"context"
	"notification/internal/app/application/dto"
	"notification/internal/app/domain/vo"
	"notification/internal/pkg/metrics"
)

func (s *Service) SmsSend(ctx context.Context, notification *dto.Notification) error {
	phoneNumber, err := vo.NewPhoneNumber(notification.Credential)
	if err != nil {
		return err
	}

	if err := s.SMS.Send(phoneNumber.Value, notification.Message); err != nil {
		metrics.NotificationsFailed.WithLabelValues("sms").Inc()
		return err
	}

	metrics.NotificationsSent.WithLabelValues("sms").Inc()
	return nil
}
