package publisher

import (
	"Hog-auth/internal/app/domain/events"
	"context"
)

type Publisher interface {
	Publish(ctx context.Context, event events.Event) error
}
