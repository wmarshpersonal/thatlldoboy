package cpu

import (
	"go.uber.org/fx"
)

var Module = fx.Module("cpu",
	fx.Provide(
		NewCPUState,
	),
)
