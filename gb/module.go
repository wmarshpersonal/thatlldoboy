package gb

import (
	"go.uber.org/fx"
)

var Module = fx.Module("gb",
	fx.Provide(
		NewDMGTimer,
		fx.Annotate(
			NewCore,
			fx.As(new(Core)),
		),
	),
)
