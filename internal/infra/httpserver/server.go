package httpserver

import (
	"context"
	"fmt"

	"project/internal/infra/config"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
	"github.com/valyala/fasthttp"
	"go.uber.org/fx"
)

func NewServer(lifecycle fx.Lifecycle, app *fiber.App, cfg *config.Config) *fasthttp.Server {
	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Info("Starting HTTP server...")
			go func() {
				addr := fmt.Sprintf(":%s", cfg.Server.Port)

				if err := app.Listen(addr); err != nil {
					log.Errorf("Fiber server stopped: %v", err)
				}
			}()

			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("Shutting down HTTP server...")
			return app.ShutdownWithContext(ctx)
		},
	})

	return app.Server()
}
