package config

import (
	"project/pkg"

	"go.uber.org/fx"
)

var Module = fx.Provide(NewConfig, pkg.NewLogger)
