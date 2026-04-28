package fiber

import (
	erros "Hog-auth/internal/app/adapters/primary/http-adapter/errors_handler"
	"Hog-auth/internal/pkg/validator"
	"context"
	"log"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/session"
	"go.uber.org/fx"
)

const TTLState = 30 * time.Minute

type Config struct {
	Port         string
	ReadTimeout  time.Duration `koanf:"read_timeout"`
	WriteTimeout time.Duration `koanf:"write_timeout"`
	IdleTimeout  time.Duration `koanf:"idle_timeout"`
}

func New(cfg Config, validator *validator.FiberValidator) *fiber.App {
	client := fiber.New(fiber.Config{
		StructValidator: validator,
		ErrorHandler:    erros.ErrorHandler,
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

	client.Use(session.New(session.Config{
		Store: store,
	}))

	return client
}

func StartFiber(lc fx.Lifecycle, fiber *fiber.App, cfg Config) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			go func() {
				if err := fiber.Listen(cfg.Port); err != nil {
					log.Printf("fiber: server stopped: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			return fiber.Shutdown()
		},
	})
}
