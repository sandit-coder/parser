package vacancyrepo

import (
	"context"
	"time"

	"parser/internal/app/domain"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *Repository) Get(ctx context.Context, limit int, afterId *uuid.UUID, afterCreatedAt *time.Time) ([]*domain.Vacancy, error) {
	var (
		rows pgx.Rows
		err  error
	)

	if afterCreatedAt == nil || afterId == nil {
		const q = `
			SELECT id, external_id, source, title, description, url, created_at, salary_from, salary_to
			FROM vacancies
			ORDER BY created_at DESC, id DESC
			LIMIT $1`
		rows, err = r.db.Query(ctx, q, limit)
	} else {
		const q = `
			SELECT id, external_id, source, title, description, url, created_at, salary_from, salary_to
			FROM vacancies
			WHERE (created_at, id) < ($2, $3)
			ORDER BY created_at DESC, id DESC
			LIMIT $1`
		rows, err = r.db.Query(ctx, q, limit, afterCreatedAt, afterId.String())
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var vacancies = make([]*domain.Vacancy, 0, limit)
	for rows.Next() {
		var (
			id          string
			externalID  string
			source      string
			title       string
			description string
			url         string
			createdAt   pgtype.Timestamptz
			salaryFrom  pgtype.Int4
			salaryTo    pgtype.Int4
		)

		if err = rows.Scan(&id, &externalID, &source, &title, &description, &url, &createdAt, &salaryFrom, &salaryTo); err != nil {
			return nil, err
		}

		var sf, st *int
		if salaryFrom.Valid {
			v := int(salaryFrom.Int32)
			sf = &v
		}
		if salaryTo.Valid {
			v := int(salaryTo.Int32)
			st = &v
		}

		v := domain.New(id, externalID, source, title, description, url, sf, st, createdAt.Time)
		vacancies = append(vacancies, v)
	}

	return vacancies, rows.Err()
}
