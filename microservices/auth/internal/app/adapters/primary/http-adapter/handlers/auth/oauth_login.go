package auth

import (
	"github.com/gofiber/fiber/v3"
	"github.com/shareed2k/goth_fiber/v2"
)

// OauthLogin godoc
// @Summary OAuth login
// @Description Redirect to OAuth provider
// @Tags auth
// @Param provider path string true "OAuth Provider"
// @Success 302 "Redirect"
// @Failure 500 {object} string
// @Router /api/auth/v1/{provider} [get]
func (h *Handler) OauthLogin(c fiber.Ctx) error {
	return goth_fiber.BeginAuthHandler(c)
}
