package auth

import (
	"Hog-auth/internal/app/adapters/secondary/jwt"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Logout godoc
// @Summary Logout user
// @Description Invalidate refresh token and clear cookies
// @Tags auth
// @Produce json
// @Success 204 "No Content"
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /api/auth/v1/logout [post]
func (h *Handler) Logout(c fiber.Ctx) error {
	refreshToken := c.Cookies(jwt.RefreshToken)

	if err := h.service.Logout(c.Context(), refreshToken); err != nil {
		return err
	}
	past := time.Unix(1, 0)

	c.Cookie(&fiber.Cookie{
		Name:     jwt.RefreshToken,
		Value:    "",
		Path:     "/",
		Expires:  past,
		HTTPOnly: true,
		Secure:   true,
		SameSite: fiber.CookieSameSiteLaxMode,
	})

	c.Cookie(&fiber.Cookie{
		Name:     jwt.AccessToken,
		Value:    "",
		Path:     "/",
		Expires:  past,
		HTTPOnly: true,
		Secure:   true,
		SameSite: fiber.CookieSameSiteLaxMode,
	})

	return c.SendStatus(fiber.StatusNoContent)
}
