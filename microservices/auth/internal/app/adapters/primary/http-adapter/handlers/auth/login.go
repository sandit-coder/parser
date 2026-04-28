package auth

import (
	"Hog-auth/internal/app/adapters/primary/http-adapter/requests"
	"Hog-auth/internal/app/application/dto"

	"github.com/gofiber/fiber/v3"
)

// Login godoc
// @Summary Login user
// @Description Login with credential (email/phone/etc.)
// @Tags auth
// @Accept json
// @Produce json
// @Param request body requests.Login true "Login request"
// @Success 204 "No Content"
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /api/auth/v1/login [post]
func (h *Handler) Login(c fiber.Ctx) error {
	var req requests.Login

	err := c.Bind().Body(&req)
	if err != nil {
		return err
	}

	loginDto := dto.Login{
		Credential: req.Credential,
		Type:       req.Type,
	}

	err = h.service.Login(c.Context(), &loginDto)
	if err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusNoContent)
}
