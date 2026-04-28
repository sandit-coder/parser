package auth

import (
	"Hog-auth/internal/app/adapters/secondary/jwt"
	"Hog-auth/internal/app/application/dto"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/shareed2k/goth_fiber/v2"
)

// OauthCallback godoc
// @Summary OAuth callback
// @Description Handle OAuth provider callback and issue tokens
// @Tags auth
// @Param provider path string true "OAuth Provider"
// @Success 200 "OK"
// @Failure 400 {object} string
// @Failure 500 {object} string
// @Router /api/auth/v1/{provider}/callback [get]
func (h *Handler) OauthCallback(c fiber.Ctx) error {
	gothUser, err := goth_fiber.CompleteUserAuth(c)
	if err != nil {
		return err
	}

	oauthDto := dto.OauthCallback{
		Email: gothUser.Email,
	}

	tokens, err := h.service.OauthCallback(c.Context(), &oauthDto)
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

	return c.SendStatus(fiber.StatusOK)
}
