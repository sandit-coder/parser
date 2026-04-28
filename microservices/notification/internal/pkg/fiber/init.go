package fiber

import (
	"context"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"go.uber.org/fx"
)

func NewApp() *fiber.App {
	app := fiber.New()

	return app
}

func Start(lc fx.Lifecycle, app *fiber.App) {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				log.Info("http server listening")
				if err := app.Listen(":8081"); err != nil {
					log.Error("http server error")
				}
			}()
			return nil
		},
		OnStop: func(_ context.Context) error {
			return app.Shutdown()
		},
	})
}
