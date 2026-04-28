package dto

import (
	"parser/internal/app/domain"
	"time"

	"github.com/google/uuid"
)

type ListResult struct {
	Items              []*domain.Vacancy
	NextAfterID        *uuid.UUID
	NextAfterCreatedAt *time.Time
	HasMore            bool
}
