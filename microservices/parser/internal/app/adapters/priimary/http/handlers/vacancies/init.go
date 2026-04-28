package vacancies

import (
	"parser/internal/app/application/ports"
	svc "parser/internal/app/application/services/vacancies"
)

type Handler struct {
	service ports.VacancyService
}

func New(s *svc.Service) *Handler {
	return &Handler{service: s}
}
