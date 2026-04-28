package refresh_session

import (
	"Hog-auth/internal/app/domain/entities"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
)

func (r *Repository) Create(ctx context.Context, entity *entities.RefreshSession) error {
	query := `INSERT INTO refresh_sessions 
    			(id, user_id, refresh_token_hash, user_type, revoked)
				VALUES ($1, $2, $3, $4, $5)`

	conn := r.getter.DefaultTrOrDB(ctx, r.db)

	_, err := conn.Exec(
		ctx,
		query,
		entity.ID(),
		entity.UserId(),
		entity.RefreshTokenHash().Value,
		entity.UserType().Value,
		entity.Revoked(),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == pgerrcode.UniqueViolation {
				return fmt.Errorf("refresh_sessions found with id %s", entity.ID())
			}
		}
		return err
	}

	return nil
}
