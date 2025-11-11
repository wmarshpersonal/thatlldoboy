package cpu

//go:generate go run ../cmd/gen_microcode/gen_microcode.go -unprefixed ../data/defs/unprefixed.yaml -prefixed ../data/defs/prefixed.yaml -output ../cpu/microcode_gen.go

type CPUState struct {
	A, F   uint8
	B, C   uint8
	D, E   uint8
	H, L   uint8
	SP, PC uint16
	IR     uint8
	IME    bool
	IE, IF uint8

	// internals
	S      int   // m-cycle index into current op
	W, Z   uint8 // op work registers
	Adj    uint8 // signed arithmetic adjustment
	CB     bool
	Halted bool

	interrupting bool
	failedCheck  bool // true when a flag check has failed
}

func NewCPUState() *CPUState {
	return &CPUState{
		IR:  0x00,
		IF:  0xE1,
		IME: false,
		B:   0x00,
		C:   0x13,
		D:   0x00,
		E:   0xD8,
		A:   0x01,
		F:   0xB0,
		H:   0x01,
		L:   0x4D,
		SP:  0xFFFE,
		PC:  0x0100,
	}
}

type Flag uint8

const (
	FZ Flag = 0b10000000 // Zero
	FN Flag = 0b01000000 // Subtract (N)
	FH Flag = 0b00100000 // Half Carry
	FC Flag = 0b00010000 // Carry
)

func (cpu *CPUState) StepM(rd func(uint16) byte, wr func(uint16, byte)) error {
	var (
		addr       = new(uint16)
		data       = new(uint8)
		prefixedOp = cpu.CB
		didDecode  bool
	)

	switch {
	case cpu.failedCheck:
		*addr = cpu.PC
		*data = rd(*addr)
		cpu.IR = *data
		cpu.PC++
		cpu.failedCheck = false
		didDecode = true
	case cpu.interrupting:
		didDecode = cpuStepInterrupting(cpu, addr, data, rd, wr)
	default:
		var err error
		didDecode, err = cpuStep(cpu, addr, data, rd, wr)
		if err != nil {
			return err
		}
	}

	cpu.S++

	if didDecode {
		// set up for next instruction
		cpu.S = 0
		if !cpu.CB || prefixedOp { // i.e. don't do this for the 0xCB mode activation op
			cpu.CB = false
			if cpu.IME && (cpu.IE&0x1F)&cpu.IF != 0 {
				cpu.interrupting = true
				cpu.IME = false
			}
		}
	}

	return nil
}

func cpuStepInterrupting(cpu *CPUState, addr *uint16, data *uint8, rd func(uint16) byte, wr func(uint16, byte)) (didDecode bool) {
	switch cpu.S {
	case 0:
		cpu.PC--
	case 1:
		cpu.SP--
	case 2:
		*addr = cpu.SP
		*data = Hi(cpu.PC)
		wr(*addr, *data)
		cpu.SP--
	case 3:
		*addr = cpu.SP
		*data = Lo(cpu.PC)
		wr(*addr, *data)
		switch {
		case (cpu.IF&cpu.IE)&1 == 1:
			cpu.IF &= ^uint8(1)
			cpu.PC = 0x0040
		case (cpu.IF&cpu.IE)&2 == 2:
			cpu.IF &= ^uint8(2)
			cpu.PC = 0x0048
		case (cpu.IF&cpu.IE)&4 == 4:
			cpu.IF &= ^uint8(4)
			cpu.PC = 0x0050
		case (cpu.IF&cpu.IE)&8 == 8:
			cpu.IF &= ^uint8(8)
			cpu.PC = 0x0058
		case (cpu.IF&cpu.IE)&16 == 16:
			cpu.IF &= ^uint8(16)
			cpu.PC = 0x0060
		default:
			cpu.PC = 0x0000
		}
	case 4:
		*addr = cpu.PC
		*data = rd(*addr)
		cpu.IR = *data
		cpu.PC++
		cpu.interrupting = false
		didDecode = true
	default:
		panic("bad interrupt step")
	}
	return
}
