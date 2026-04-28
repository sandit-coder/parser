package publisher

import (
	"Hog-auth/internal/app/domain/events"
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

func (p *KafkaAdapterPublisher) Publish(ctx context.Context, event events.Event) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	publishCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	record := &kgo.Record{
		Topic: event.Topic(),
		Value: data,
	}

	res := p.client.ProduceSync(publishCtx, record)

	if err := res.FirstErr(); err != nil {
		slog.Error("failed to produce",
			"err", err,
			"topic", record.Topic,
		)
		return err
	}

	return nil
}
