package vacancyrepo

import (
	"context"
	"fmt"
	"parser/internal/app/domain"
)

func (r *Repository) Upsert(ctx context.Context, vacancies []*domain.Vacancy) error {
	const q = `
		INSERT INTO vacancies (id, external_id, source, title, description, url, salary_from, salary_to, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (external_id, source) DO UPDATE SET
			title       = EXCLUDED.title,
			description = EXCLUDED.description,
			url         = EXCLUDED.url,
			salary_from = EXCLUDED.salary_from,
			salary_to   = EXCLUDED.salary_to`

	for _, v := range vacancies {
		if _, err := r.db.Exec(ctx, q,
			v.ID().String(),
			v.ExternalID(),
			v.Source(),
			v.Title(),
			v.Description(),
			v.URL(),
			v.SalaryFrom(),
			v.SalaryTo(),
			v.CreatedAt(),
		); err != nil {
			return fmt.Errorf("upsert vacancy %s/%s: %w", v.Source(), v.ExternalID(), err)
		}
	}

	return nil
}
