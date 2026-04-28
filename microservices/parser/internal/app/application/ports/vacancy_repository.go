package ports

import (
	"context"
	"parser/internal/app/domain"
	"time"

	"github.com/google/uuid"
)

type VacancyRepository interface {
	Get(ctx context.Context, limit int, afterId *uuid.UUID, afterCreatedAt *time.Time) ([]*domain.Vacancy, error)
	Upsert(ctx context.Context, vacancies []*domain.Vacancy) error
}
