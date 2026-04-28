package converters

import (
	"parser/internal/app/application/dto"
	"parser/internal/app/domain"
)

func VacancyToDto(v *domain.Vacancy) dto.Vacancy {
	return dto.Vacancy{
		Id:          v.ID(),
		Title:       v.Title(),
		Description: v.Description(),
		URL:         v.URL(),
		Source:      v.Source(),
		SalaryFrom:  v.SalaryFrom(),
		SalaryTo:    v.SalaryTo(),
		CreatedAt:   v.CreatedAt().UTC(),
	}
}
