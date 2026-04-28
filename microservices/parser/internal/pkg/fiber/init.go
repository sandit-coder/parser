package fiber

import (
	"context"
	"log"
	"parser/internal/pkg/validator"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"go.uber.org/fx"
)

const TTLState = 30 * time.Minute

type Config struct {
	Port         string        `koanf:"port"`
	ReadTimeout  time.Duration `koanf:"read_timeout"`
	WriteTimeout time.Duration `koanf:"write_timeout"`
	IdleTimeout  time.Duration `koanf:"idle_timeout"`
}

func NewServer(cfg Config, v *validator.FiberValidator) *fiber.App {
	app := fiber.New(fiber.Config{
		StructValidator: v,
		ReadTimeout:     cfg.ReadTimeout,
		WriteTimeout:    cfg.WriteTimeout,
		IdleTimeout:     cfg.IdleTimeout,
	})

	store := session.NewStore(session.Config{
		IdleTimeout:     TTLState,
		AbsoluteTimeout: 0,
		CookieHTTPOnly:  true,
		CookieSecure:    false,
		CookieSameSite:  "Lax",
	})

	app.Use(session.New(session.Config{
		Store: store,
	}))

	return app
}

func StartFiber(lc fx.Lifecycle, app *fiber.App, cfg Config) {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				if err := app.Listen(cfg.Port); err != nil {
					log.Println("fiber server stopped:", err)
				}
			}()
			return nil
		},
		OnStop: func(_ context.Context) error {
			return app.Shutdown()
		},
	})
}
