package refresh_session

import (
	"Hog-auth/internal/app/application/ports/repostiries"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	db     *pgxpool.Pool
	getter *trmpgx.CtxGetter
}

func NewRepository(db *pgxpool.Pool) repostiries.RefreshSession {
	return &Repository{
		db:     db,
		getter: trmpgx.DefaultCtxGetter,
	}
}
