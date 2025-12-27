package database

import (
	"project/internal/infra/database/itemsdb"

	"go.uber.org/fx"
)

var Module = fx.Options(fx.Provide(NewSQLiteConnection), itemsdb.Module)
