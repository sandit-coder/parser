package auth

import (
	"Hog-auth/internal/app/adapters/primary/http-adapter/requests"
	"Hog-auth/internal/app/adapters/secondary/jwt"
	"Hog-auth/internal/app/application/dto"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Verification godoc
// @Summary Verify user
// @Description Verify user with code
// @Tags auth
// @Accept json
// @Produce json
// @Param request body requests.Verification true "Verification request"
// @Success 200 {string} string "User ID"
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Failure 404 {object} string
// @Router /api/auth/v1/verification [post]
func (h *Handler) Verification(c fiber.Ctx) error {
	var req requests.Verification

	if err := c.Bind().Body(&req); err != nil {
		return err
	}

	verificationDto := dto.Verify{
		Credential: req.Credential,
		Code:       req.Code,
		Role:       req.Role,
		Type:       req.Type,
	}

	id, tokens, err := h.service.Verify(c.Context(), &verificationDto)
	if err != nil {
		return err
	}

	c.Cookie(&fiber.Cookie{
		Name:     jwt.AccessToken,
		Value:    tokens.AccessToken,
		SameSite: fiber.CookieSameSiteStrictMode,
		HTTPOnly: true,
		Secure:   true,
		Expires:  time.Now().Add(jwt.ExpireAccessToken),
	})

	c.Cookie(&fiber.Cookie{
		Name:     jwt.RefreshToken,
		Value:    tokens.RefreshToken,
		SameSite: fiber.CookieSameSiteStrictMode,
		HTTPOnly: true,
		Secure:   true,
		Expires:  time.Now().Add(jwt.ExpireRefreshToken),
	})

	return c.Status(fiber.StatusOK).JSON(id)
}
