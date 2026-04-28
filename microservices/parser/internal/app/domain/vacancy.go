package domain

import (
	"time"

	"github.com/google/uuid"
)

type Vacancy struct {
	id          uuid.UUID
	externalID  string
	source      string
	title       string
	description string
	url         string
	salaryFrom  *int
	salaryTo    *int
	createdAt   time.Time
}

func New(id, externalID, source, title, description, url string, salaryFrom, salaryTo *int, createdAt time.Time) *Vacancy {
	parsedID, err := uuid.Parse(id)
	if err != nil {
		parsedID = uuid.New()
	}
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	return &Vacancy{
		id:          parsedID,
		externalID:  externalID,
		source:      source,
		title:       title,
		description: description,
		url:         url,
		salaryFrom:  salaryFrom,
		salaryTo:    salaryTo,
		createdAt:   createdAt,
	}
}

func (v *Vacancy) ID() uuid.UUID        { return v.id }
func (v *Vacancy) ExternalID() string   { return v.externalID }
func (v *Vacancy) Source() string       { return v.source }
func (v *Vacancy) Title() string        { return v.title }
func (v *Vacancy) Description() string  { return v.description }
func (v *Vacancy) URL() string          { return v.url }
func (v *Vacancy) SalaryFrom() *int     { return v.salaryFrom }
func (v *Vacancy) SalaryTo() *int       { return v.salaryTo }
func (v *Vacancy) CreatedAt() time.Time { return v.createdAt }
