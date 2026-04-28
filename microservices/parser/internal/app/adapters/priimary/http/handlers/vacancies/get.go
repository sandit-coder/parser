package vacancies

import (
	"parser/internal/app/application/converters"
	"parser/internal/app/application/dto"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type listRequest struct {
	AfterID        string `query:"after_id"         validate:"omitempty,uuid"`
	AfterCreatedAt string `query:"after_created_at" validate:"omitempty"`
	Limit          int    `query:"limit"            validate:"required,min=1,max=100"`
}

func (h *Handler) Get(c fiber.Ctx) error {
	var req listRequest
	if err := c.Bind().Query(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	var afterId *uuid.UUID
	if req.AfterID != "" {
		id, err := uuid.Parse(req.AfterID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid after_id"})
		}
		afterId = &id
	}

	var afterCreatedAt *time.Time
	if req.AfterCreatedAt != "" {
		t, err := time.Parse(time.RFC3339, req.AfterCreatedAt)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid after_created_at, use RFC3339"})
		}
		afterCreatedAt = &t
	}

	result, err := h.service.Get(c.Context(), req.Limit, afterId, afterCreatedAt)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	items := make([]dto.Vacancy, len(result.Items))
	for i, v := range result.Items {
		items[i] = converters.VacancyToDto(v)
	}

	return c.JSON(fiber.Map{
		"items":                 items,
		"has_more":              result.HasMore,
		"next_after_id":         result.NextAfterID,
		"next_after_created_at": result.NextAfterCreatedAt,
	})
}
