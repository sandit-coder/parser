package dto

import (
	"time"

	"github.com/google/uuid"
)

type Vacancy struct {
	Id          uuid.UUID `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	URL         string    `json:"url"`
	Source      string    `json:"source"`
	SalaryFrom  *int      `json:"salary_from"`
	SalaryTo    *int      `json:"salary_to"`
	CreatedAt   time.Time `json:"created_at"`
}
