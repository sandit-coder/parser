package ports

import (
	"context"
	"time"
)

type Scraper interface {
	Fetch(ctx context.Context, since time.Time) ([]byte, error)
}
