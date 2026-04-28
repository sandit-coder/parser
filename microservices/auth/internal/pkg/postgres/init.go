package postgres

import (
	"context"

	trmpg "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/fx"
)

type Config struct {
	Dsn string `koanf:"dsn"`
}

func New(cfg Config) *pgxpool.Pool {

	db, err := pgxpool.New(context.Background(), cfg.Dsn)
	if err != nil {
		return nil
	}

	return db
}

func NewTransactionManager(pool *pgxpool.Pool) trm.Manager {
	return manager.Must(trmpg.NewDefaultFactory(pool))
}

func Ping(lc fx.Lifecycle, pool *pgxpool.Pool) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := pool.Ping(ctx); err != nil {
				return err
			}
			return nil
		},
		OnStop: func(ctx context.Context) error {
			pool.Close()
			return nil
		},
	})
}
