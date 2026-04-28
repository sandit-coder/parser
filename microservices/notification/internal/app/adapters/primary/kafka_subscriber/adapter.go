package kafka_subscriber

import (
	"context"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.uber.org/fx"
)

func (c *Adapter) StartConsumer(ctx context.Context, cl *kgo.Client) {
	for {
		if err := ctx.Err(); err != nil {
			return
		}

		fetches := cl.PollFetches(ctx)

		if err := fetches.Err(); err != nil {
			c.logger.Error("kafka fetch error", "err", err)
			continue
		}

		fetches.EachRecord(func(r *kgo.Record) {
			if h, ok := c.handlers[r.Topic]; ok {
				if err := h(ctx, r); err != nil {
					c.logger.Error("kafka handler error", "err", err, "topic", r.Topic)
				}
				cl.MarkCommitRecords(r)
			} else {
				cl.MarkCommitRecords(r)
				c.logger.Warn("no handler for topic", "topic", r.Topic)
			}
		})

		cl.AllowRebalance()
	}
}

func RunKafkaConsumer(lc fx.Lifecycle, adapter *Adapter, client *kgo.Client) {
	ctx, cancel := context.WithCancel(context.Background())

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go adapter.StartConsumer(ctx, client)
			return nil
		},
		OnStop: func(_ context.Context) error {
			cancel()
			client.Close()
			return nil
		},
	})
}
