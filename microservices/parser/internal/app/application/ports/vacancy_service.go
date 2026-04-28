package ports

import (
	"context"
	"parser/internal/app/application/dto"
	"time"

	"github.com/google/uuid"
)

type VacancyService interface {
	Get(ctx context.Context, limit int, afterId *uuid.UUID, afterCreatedAt *time.Time) (*dto.ListResult, error)
}
