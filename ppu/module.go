package ppu

import (
	"go.uber.org/fx"
)

var Module = fx.Module("ppu",
	fx.Provide(
		NewDMG0PPU,
		NewPixelBuffer,
		func() *VRAM { return new(VRAM) },
	),
)
