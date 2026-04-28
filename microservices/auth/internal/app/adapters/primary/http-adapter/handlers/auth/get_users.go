package auth

import (
	"Hog-auth/internal/app/application/dto"
	"Hog-auth/internal/app/domain/pagination"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

// GetUsers godoc
// @Summary      Список пользователей (keyset-пагинация)
// @Tags         users
// @Produce      json
// @Param        after_id  query  string  false  "Курсор: ID последнего пользователя с предыдущей страницы (из поля next_cursor предыдущего ответа)"
// @Param        limit     query  int     false  "Размер страницы (по умолчанию 20, максимум 100)"
// @Success      200  {object}  getUsersResponse
// @Router       /api/auth/v1/users [get]
func (h *Handler) GetUsers(c fiber.Ctx) error {
	limit := defaultLimit
	if raw := c.Query("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return fiber.NewError(fiber.StatusBadRequest, "limit must be a positive integer")
		}
		if n > maxLimit {
			n = maxLimit
		}
		limit = n
	}

	page := pagination.KeysetPage{Limit: limit}

	if raw := c.Query("after_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "after_id must be a valid UUID")
		}
		page.AfterID = &id
	}

	result, err := h.service.GetUsers(c.Context(), page)
	if err != nil {
		return err
	}

	resp := getUsersResponse{
		Items:   result.Items,
		HasMore: result.NextCursor != nil,
		Total:   result.Total,
	}
	if result.NextCursor != nil {
		s := result.NextCursor.String()
		resp.NextCursor = &s
	}

	return c.JSON(resp)
}

type getUsersResponse struct {
	Items      []dto.UserListItem `json:"items"`
	HasMore    bool               `json:"has_more"`
	NextCursor *string            `json:"next_cursor,omitempty"`
	Total      int64              `json:"total"`
}
