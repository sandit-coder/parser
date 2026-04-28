package user

import (
	"Hog-auth/internal/app/application/errors"
	"context"
	"fmt"

	"github.com/google/uuid"
)

func (repo *Repository) Delete(ctx context.Context, id uuid.UUID) error {
	query := "DELETE FROM users WHERE id = $1"

	commandTag, err := repo.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("errors_handler deleting jwt: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("jwt with id %s %w", id, errors.NotFound)
	}

	return nil
}
