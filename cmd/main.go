package main

import (
	"project/internal/domain/items"
	"project/internal/infra/config"
	"project/internal/infra/database"
	"project/internal/infra/httpserver"
	"project/internal/infra/httpserver/controllers"
	"project/internal/infra/httpserver/routers"

	"github.com/valyala/fasthttp"
	"go.uber.org/fx"
)

func startApp() {
	// NOTE: fx's setup
	app := fx.New(
		config.Module,
		database.Module,
		controllers.Module,
		items.Module,
		routers.Module,
		httpserver.Module,
		fx.Invoke(func(*fasthttp.Server) {}),
	)

	app.Run()
}

func main() {
	config.LoadENV()
	startApp()
}
