package ports

import (
	"context"
	"parser/internal/app/domain"
)

type Parser interface {
	Parse(ctx context.Context, source string, data []byte) ([]*domain.Vacancy, error)
}
