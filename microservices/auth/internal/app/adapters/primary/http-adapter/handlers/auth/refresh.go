package auth

import (
	"Hog-auth/internal/app/adapters/secondary/jwt"
	"time"

	"github.com/gofiber/fiber/v3"
)

// Refresh godoc
// @Summary Refresh access token
// @Description Create new access token from refresh token cookie
// @Tags auth
// @Produce json
// @Success 200 "OK"
// @Failure 401 {object} string
// @Failure 500 {object} string
// @Router /api/auth/v1/refresh [post]
func (h *Handler) Refresh(c fiber.Ctx) error {
	refreshToken := c.Cookies(jwt.RefreshToken)

	accessToken, err := h.service.Refresh(c.Context(), refreshToken)
	if err != nil {
		return err
	}

	c.Cookie(&fiber.Cookie{
		Name:     jwt.AccessToken,
		Value:    accessToken,
		SameSite: fiber.CookieSameSiteStrictMode,
		HTTPOnly: true,
		Secure:   true,
		Expires:  time.Now().Add(jwt.ExpireAccessToken),
	})

	return c.SendStatus(fiber.StatusOK)
}
