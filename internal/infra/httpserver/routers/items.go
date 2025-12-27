package routers

import (
	"project/internal/infra/httpserver/controllers"

	"github.com/gofiber/fiber/v3"
)

type ItemsRouter struct {
	controller *controllers.ItemsController
}

func (i *ItemsRouter) Load(r *fiber.App) {
	r.Get("/api/v1/items", i.controller.Find)
}

func NewItemsRouter(
	controller *controllers.ItemsController,
) *ItemsRouter {
	return &ItemsRouter{
		controller: controller,
	}
}
