package kafka

import (
	"log/slog"
	"strings"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kslog"
)

const (
	AuthUserLoginVerificationRequested = "auth.user.login.verification.requested"
)

type Config struct {
	Hosts         string `koanf:"hosts"`
	ConsumerGroup string `koanf:"consumer_group"`
}

func New(l *slog.Logger, cfg Config) (*kgo.Client, error) {
	seeds := strings.Split(cfg.Hosts, ",")

	opts := []kgo.Opt{
		kgo.SeedBrokers(seeds...),
		kgo.ConsumerGroup(cfg.ConsumerGroup),
		kgo.ConsumeTopics(AuthUserLoginVerificationRequested),
		kgo.WithLogger(kslog.New(l)),
		kgo.AllowAutoTopicCreation(),
	}

	client, err := kgo.NewClient(opts...)
	if err != nil {
		return nil, err
	}

	return client, nil
}
