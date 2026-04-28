package vacancies

import (
	"context"
	"fmt"
	"parser/internal/app/application/dto"
	"time"

	"github.com/google/uuid"
)

func (s *Service) Get(ctx context.Context, limit int, afterId *uuid.UUID, afterCreatedAt *time.Time) (*dto.ListResult, error) {
	if limit <= 0 {
		limit = 20
	}

	items, err := s.repo.Get(ctx,
		limit+1,
		afterId,
		afterCreatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("get vacancies: %w", err)
	}

	hasMore := len(items) > limit
	if hasMore {
		items = items[:limit]
	}

	var nextAfterID *uuid.UUID
	var nextAfterCreatedAt *time.Time
	if hasMore && len(items) > 0 {
		last := items[len(items)-1]
		id := last.ID()
		nextAfterID = &id
		t := last.CreatedAt()
		nextAfterCreatedAt = &t
	}

	return &dto.ListResult{
		Items:              items,
		NextAfterID:        nextAfterID,
		NextAfterCreatedAt: nextAfterCreatedAt,
		HasMore:            hasMore,
	}, nil
}
