package publisher

import (
	"Hog-auth/internal/app/application/ports/publisher"
	"Hog-auth/internal/pkg/kafka"
	"log/slog"

	"github.com/twmb/franz-go/pkg/kgo"
)

type KafkaAdapterPublisher struct {
	logger *slog.Logger
	config kafka.Config
	client *kgo.Client
}

func New(logger *slog.Logger, client *kgo.Client, config kafka.Config) publisher.Publisher {
	return &KafkaAdapterPublisher{
		logger: logger,
		config: config,
		client: client,
	}
}
