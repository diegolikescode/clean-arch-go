package routers

import (
	"project/internal/infra/config"

	"github.com/gofiber/fiber/v3"
)

type Router interface {
	Load()
}

func NewRouter(
	itemsRouter *ItemsRouter,
	healthRouter *HealthRouter,
	config *config.Config,
) *fiber.App {
	cfg := fiber.Config{
		AppName:       "ilove-meli",
		CaseSensitive: false,
	}

	r := fiber.New(cfg)

	itemsRouter.Load(r)
	healthRouter.Load(r)

	return r
}
