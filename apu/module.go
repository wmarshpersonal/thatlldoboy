package apu

import (
	"go.uber.org/fx"
)

var Module = fx.Module("apu",
	fx.Provide(
		NewDMG0APU,
	),
)
