package gb

import (
	"github.com/wmarshpersonal/thatlldoboy/apu"
	"github.com/wmarshpersonal/thatlldoboy/cartridge"
	"github.com/wmarshpersonal/thatlldoboy/cpu"
	"github.com/wmarshpersonal/thatlldoboy/ppu"
)

type Core interface {
	RunMCycle() ([4]byte, error)
	LY() uint8
	UpdateJoyState(JoyState)
}

type core struct {
	cpu      *cpu.CPUState
	ppu      *ppu.PPU
	apu      *apu.APU
	timer    *Timer
	joyState JoyState
	joyReg   byte

	wram [0x2000]byte
	hram [0x7F]byte

	mbc  cartridge.MBC
	vram *ppu.VRAM
}

func NewCore(
	cpu *cpu.CPUState,
	ppu *ppu.PPU,
	apu *apu.APU,
	timer *Timer,
	mbc cartridge.MBC,
	vram *ppu.VRAM,
) *core {
	return &core{
		cpu:   cpu,
		ppu:   ppu,
		apu:   apu,
		timer: timer,

		mbc:  mbc,
		vram: vram,
	}
}

func (core *core) RunMCycle() ([4]byte, error) {
	// TODO: implement real bus logic.
	// This current implementation doesn't emulate quirks, contention etc. accurately,
	// but is good enough for playing games. Hey, even the GBC didn't emulate the original
	// Game Boy's quirks.

	var samples [4]byte

	// t-cycle components (timer, APU, DMA & PPU)
	for i := range 4 {
		// dma
		dmaActive, dmaAddr := core.ppu.DMA.StartCycle()
		var dmaData byte
		if dmaActive {
			dmaData = core.Read(dmaAddr)
		}
		core.ppu.DMA.Step(&core.ppu.OAM, dmaData)

		prevVblankLine := core.ppu.VBlankLine
		prevStatLine := core.ppu.STATLine
		core.ppu.StepT()

		// ppu interrupts
		if core.ppu.VBlankLine && !prevVblankLine {
			core.cpu.IF |= 1
		}
		if core.ppu.STATLine && !prevStatLine {
			core.cpu.IF |= 2
		}

		prevTimerLine := core.timer.IR
		core.timer.Step()
		if core.timer.IR && !prevTimerLine {
			core.cpu.IF |= 4
		}

		// apu
		samples[i] = core.apu.StepT(core.timer.Read(DIV))
	}

	// cpu
	if core.cpu.Halted && core.cpu.IE&core.cpu.IF != 0 {
		core.cpu.Halted = false
	}

	if !core.cpu.Halted {
		err := core.cpu.StepM(core.Read, core.Write)
		if err != nil {
			return samples, err
		}
	}

	return samples, nil
}

func (core *core) UpdateJoyState(s JoyState) {
	core.joyState = s
}

func (core *core) Read(addr uint16) uint8 {
	switch {
	case addr <= 0x7FFF: // rom
		return core.mbc.Read(addr)
	case addr <= 0x9FFF: // vram
		return core.vram[addr&0x1FFF]
	case addr <= 0xBFFF: // external cart ram
		return core.mbc.Read(addr)
	case addr <= 0xDFFF: // WRAM
		return core.wram[addr&0x1FFF]
	case addr <= 0xFDFF: // echo WRAM
		return core.wram[addr&0x1FFF]
	case addr >= 0xFE00 && addr <= 0xFE9F: // OAM
		return core.ppu.OAM[addr&0x9F]
	case addr >= 0xFEA0 && addr <= 0xFEFF: // Unusable
		return 0x00
	case addr == 0xFF00: // JOY
		return core.ReadJoy()
	case addr == 0xFF04: // DIV
		return core.timer.Read(DIV)
	case addr == 0xFF05: // TIMA
		return core.timer.Read(TIMA)
	case addr == 0xFF06: // TMA
		return core.timer.Read(TMA)
	case addr == 0xFF07: // TAC
		return core.timer.Read(TAC)
	case addr == 0xFF0F: // IF
		return core.cpu.IF
	case addr == 0xFF10: // NR10
		return core.apu.ReadRegister(apu.NR10)
	case addr == 0xFF11: // NR11
		return core.apu.ReadRegister(apu.NR11)
	case addr == 0xFF12: // NR12
		return core.apu.ReadRegister(apu.NR12)
	case addr == 0xFF13: // NR13
		return core.apu.ReadRegister(apu.NR13)
	case addr == 0xFF14: // NR14
		return core.apu.ReadRegister(apu.NR14)
	case addr == 0xFF15: // NR20
		return 0xFF
	case addr == 0xFF16: // NR21
		return core.apu.ReadRegister(apu.NR21)
	case addr == 0xFF17: // NR22
		return core.apu.ReadRegister(apu.NR22)
	case addr == 0xFF18: // NR23
		return core.apu.ReadRegister(apu.NR23)
	case addr == 0xFF19: // NR24
		return core.apu.ReadRegister(apu.NR24)
	case addr == 0xFF1A: // NR30
		return core.apu.ReadRegister(apu.NR30)
	case addr == 0xFF1B: // NR31
		return core.apu.ReadRegister(apu.NR31)
	case addr == 0xFF1C: // NR32
		return core.apu.ReadRegister(apu.NR32)
	case addr == 0xFF1D: // NR33
		return core.apu.ReadRegister(apu.NR33)
	case addr == 0xFF1E: // NR34
		return core.apu.ReadRegister(apu.NR34)
	case addr == 0xFF1F: // NR40
		return 0xFF
	case addr == 0xFF20: // NR41
		return core.apu.ReadRegister(apu.NR41)
	case addr == 0xFF21: // NR42
		return core.apu.ReadRegister(apu.NR42)
	case addr == 0xFF22: // NR43
		return core.apu.ReadRegister(apu.NR43)
	case addr == 0xFF23: // NR44
		return core.apu.ReadRegister(apu.NR44)
	case addr == 0xFF24: // NR50
		return core.apu.ReadRegister(apu.NR50)
	case addr == 0xFF25: // NR51
		return core.apu.ReadRegister(apu.NR51)
	case addr == 0xFF26: // NR52
		return core.apu.ReadRegister(apu.NR52)
	case addr == 0xFF27 || addr == 0xFF28 || addr == 0xFF29 || addr == 0xFF2A || addr == 0xFF2B || addr == 0xFF2C || addr == 0xFF2D || addr == 0xFF2E || addr == 0xFF2F: // empty APU registers
		return 0xFF
	case addr >= 0xFF30 && addr <= 0xFF3F: // Wave RAM
		return core.apu.ReadWave(int(addr) & 0xF)
	case addr >= 0xFF40 && addr <= 0xFF4B: // PPU
		return core.ppu.ReadRegister(int(addr & 0xF))
	case addr >= 0xFF80 && addr <= 0xFFFE: // HRAM
		return core.hram[addr&0x7F]
	case addr == 0xFFFF: // IE
		return core.cpu.IE
	default:
		return 0x00
	}
}

func (core *core) Write(addr uint16, v uint8) {
	switch {
	case addr <= 0x7FFF: // rom
		core.mbc.Write(addr, v)
	case addr <= 0x9FFF: // vram
		core.vram[addr&0x1FFF] = v
	case addr <= 0xBFFF: // external cart ram
		core.mbc.Write(addr, v)
	case addr <= 0xDFFF: // WRAM
		core.wram[addr&0x1FFF] = v
	case addr <= 0xFDFF: // ECHO WRAM
		core.wram[addr&0x1FFF] = v
	case addr >= 0xFE00 && addr <= 0xFE9F: // OAM
		core.ppu.OAM[addr&0x9F] = v
	case addr >= 0xFEA0 && addr <= 0xFEFF: // Unusable
	case addr == 0xFF00: // JOY
		core.WriteJoy(v)
	case addr == 0xFF04: // DIV
		core.timer.Write(DIV, v)
	case addr == 0xFF05: // TIMA
		core.timer.Write(TIMA, v)
	case addr == 0xFF06: // TMA
		core.timer.Write(TMA, v)
	case addr == 0xFF07: // TAC
		core.timer.Write(TAC, v)
	case addr == 0xFF0F: // IF
		core.cpu.IF = v & 0x1F
	case addr == 0xFF10: // NR10
		core.apu.WriteRegister(apu.NR10, v)
	case addr == 0xFF11: // NR11
		core.apu.WriteRegister(apu.NR11, v)
	case addr == 0xFF12: // NR12
		core.apu.WriteRegister(apu.NR12, v)
	case addr == 0xFF13: // NR13
		core.apu.WriteRegister(apu.NR13, v)
	case addr == 0xFF14: // NR14
		core.apu.WriteRegister(apu.NR14, v)
	case addr == 0xFF16: // NR21
		core.apu.WriteRegister(apu.NR21, v)
	case addr == 0xFF17: // NR22
		core.apu.WriteRegister(apu.NR22, v)
	case addr == 0xFF18: // NR23
		core.apu.WriteRegister(apu.NR23, v)
	case addr == 0xFF19: // NR24
		core.apu.WriteRegister(apu.NR24, v)
	case addr == 0xFF1A: // NR30
		core.apu.WriteRegister(apu.NR30, v)
	case addr == 0xFF1B: // NR31
		core.apu.WriteRegister(apu.NR31, v)
	case addr == 0xFF1C: // NR32
		core.apu.WriteRegister(apu.NR32, v)
	case addr == 0xFF1D: // NR33
		core.apu.WriteRegister(apu.NR33, v)
	case addr == 0xFF1E: // NR34
		core.apu.WriteRegister(apu.NR34, v)
	case addr == 0xFF20: // NR41
		core.apu.WriteRegister(apu.NR41, v)
	case addr == 0xFF21: // NR42
		core.apu.WriteRegister(apu.NR42, v)
	case addr == 0xFF22: // NR43
		core.apu.WriteRegister(apu.NR43, v)
	case addr == 0xFF23: // NR44
		core.apu.WriteRegister(apu.NR44, v)
	case addr == 0xFF24: // NR50
		core.apu.WriteRegister(apu.NR50, v)
	case addr == 0xFF25: // NR51
		core.apu.WriteRegister(apu.NR51, v)
	case addr == 0xFF26: // NR52
		core.apu.WriteRegister(apu.NR52, v)
	case addr >= 0xFF30 && addr <= 0xFF3F: // Wave RAM
		core.apu.WriteWave(int(addr)&0xF, v)
	case addr >= 0xFF40 && addr <= 0xFF4B: // PPU
		core.ppu.WriteRegister(int(addr&0xF), v)
	case addr >= 0xFF80 && addr <= 0xFFFE: // HRAM
		core.hram[addr&0x7F] = v
	case addr == 0xFFFF: // IE
		core.cpu.IE = v & 0x1F
	}
}

func (core *core) LY() uint8 {
	return core.ppu.ReadRegister(ppu.LY)
}

func (core *core) WriteJoy(v byte) {
	core.joyReg = v & 0x30
}

func (core *core) ReadJoy() byte {
	v := core.joyReg&0x30 | 0xF

	if v&0x10 == 0 {
		if core.joyState&JoyRight != 0 {
			v &= ^byte(0b0001)
		}
		if core.joyState&JoyLeft != 0 {
			v &= ^byte(0b0010)
		}
		if core.joyState&JoyUp != 0 {
			v &= ^byte(0b0100)
		}
		if core.joyState&JoyDown != 0 {
			v &= ^byte(0b1000)
		}
	}

	if v&0x20 == 0 {
		if core.joyState&JoyA != 0 {
			v &= ^byte(0b0001)
		}
		if core.joyState&JoyB != 0 {
			v &= ^byte(0b0010)
		}
		if core.joyState&JoySelect != 0 {
			v &= ^byte(0b0100)
		}
		if core.joyState&JoyStart != 0 {
			v &= ^byte(0b1000)
		}
	}

	return v
}
