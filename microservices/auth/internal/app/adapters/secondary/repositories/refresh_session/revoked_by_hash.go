package refresh_session

import (
	appErr "Hog-auth/internal/app/application/errors"
	"context"
	"fmt"
)

func (r *Repository) RevokedByHash(ctx context.Context, hash string) error {
	query := "UPDATE refresh_sessions SET revoked = true WHERE refresh_token_hash = $1"

	conn := r.getter.DefaultTrOrDB(ctx, r.db)

	commandTag, err := conn.Exec(ctx, query, hash)
	if err != nil {
		return fmt.Errorf("failed to update refreshSession: %w", err)
	}

	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("refreshSession: %w", appErr.NotFound)
	}

	return nil
}
