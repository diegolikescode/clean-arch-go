package items

import "go.uber.org/fx"

var Module = fx.Provide(NewFindItems)
