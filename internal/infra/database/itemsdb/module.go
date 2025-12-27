package itemsdb

import (
	"project/internal/domain/items"

	"go.uber.org/fx"
)

var Module = fx.Provide(
	fx.Annotate(
		NewItemRepository,
		fx.As(new(items.Repository)),
	),
)
