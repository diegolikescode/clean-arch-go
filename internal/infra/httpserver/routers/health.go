package routers

import (
	"project/internal/infra/httpserver/controllers"

	"github.com/gofiber/fiber/v3"
)

type HealthRouter struct {
	controller *controllers.HealthController
}

func (h *HealthRouter) Load(r *fiber.App) {
	r.Get("/api/health", h.controller.Health)
}

func NewHealthRouter(
	controller *controllers.HealthController,
) *HealthRouter {
	return &HealthRouter{
		controller: controller,
	}
}
