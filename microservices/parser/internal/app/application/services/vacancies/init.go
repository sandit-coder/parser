package vacancies

import (
	"log/slog"
	"parser/internal/app/application/ports"
)

type Service struct {
	logger *slog.Logger
	repo   ports.VacancyRepository
}

func New(logger *slog.Logger, repo ports.VacancyRepository) *Service {
	return &Service{logger: logger, repo: repo}
}
