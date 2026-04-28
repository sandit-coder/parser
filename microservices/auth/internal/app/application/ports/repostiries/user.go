package repostiries

import (
	"Hog-auth/internal/app/domain/entities"
	"Hog-auth/internal/app/domain/pagination"
	"context"

	"github.com/google/uuid"
)

type User interface {
	CreateIfNotExists(ctx context.Context, user *entities.User) (uuid.UUID, error)

	Update(ctx context.Context, entity *entities.User) error
	Delete(ctx context.Context, id uuid.UUID) error

	GetByCredential(ctx context.Context, credential string) (*entities.User, error)
	GetById(ctx context.Context, id uuid.UUID) (*entities.User, error)
	Get(ctx context.Context, page pagination.KeysetPage) (*pagination.KeysetResult[entities.User], error)
}
