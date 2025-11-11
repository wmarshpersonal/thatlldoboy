package cpu

func aluInc(v, f uint8) (res, flags uint8) {
	flags = f & uint8(FC)
	if ((v&0xF)+1)&0x10 == 0x10 {
		flags |= uint8(FH)
	}
	if v == 0xFF {
		flags |= uint8(FZ)
	}
	res = v + 1
	return
}

func aluDec(v, f uint8) (res, flags uint8) {
	flags = (f & uint8(FC)) | uint8(FN)
	if ((v&0xF)-1)&0x10 == 0x10 {
		flags |= uint8(FH)
	}
	if v == 0x01 {
		flags |= uint8(FZ)
	}
	res = v - 1
	return
}

func aluAdd(l, r uint8) (res, flags uint8) {
	if ((l&0xF)+(r&0xF))&0x10 == 0x10 {
		flags |= uint8(FH)
	}
	if (uint16(l)+uint16(r))&0x100 == 0x100 {
		flags |= uint8(FC)
	}
	res = l + r
	if res == 0 {
		flags |= uint8(FZ)
	}
	return
}

func aluAdc(l, r, f uint8) (res, flags uint8) {
	var c uint8
	if f&uint8(FC) == uint8(FC) {
		c = 1
	}
	if ((l&0xF)+(r&0xF)+(c&0xF))&0x10 == 0x10 {
		flags |= uint8(FH)
	}
	if uint16(l)+uint16(r)+uint16(c) > 0xFF {
		flags |= uint8(FC)
	}
	res = l + r + c
	if res == 0 {
		flags |= uint8(FZ)
	}
	return
}

func aluAddSigned(l, r uint8) (res uint8, adj uint8) {
	resInt := int(l) + int(int8(r))
	switch {
	case resInt < 0:
		adj = 0xFF
	case resInt > 0xFF:
		adj = 1
	default:
		adj = 0
	}
	res = l + r
	return
}

func aluSub(l, r uint8) (res, flags uint8) {
	flags = uint8(FN)
	if ((l&0xF)-(r&0xF))&0x10 == 0x10 {
		flags |= uint8(FH)
	}
	if int(l)-int(r) < 0 {
		flags |= uint8(FC)
	}
	res = l - r
	if res == 0 {
		flags |= uint8(FZ)
	}
	return
}

func aluSbc(l, r, f uint8) (res, flags uint8) {
	var c uint8
	if f&uint8(FC) == uint8(FC) {
		c = 1
	}
	flags = uint8(FN)
	if ((l&0xF)-(r&0xF)-(c&0xF))&0x10 == 0x10 {
		flags |= uint8(FH)
	}
	if int(l)-int(r)-int(c) < 0 {
		flags |= uint8(FC)
	}
	res = l - (r + c)
	if res == 0 {
		flags |= uint8(FZ)
	}
	return
}

func aluXOR(a, r uint8) (res, flags uint8) {
	res = a ^ r
	if res == 0 {
		flags = uint8(FZ)
	}
	return
}

func aluOR(a, r uint8) (res, flags uint8) {
	res = a | r
	if res == 0 {
		flags = uint8(FZ)
	}
	return
}

func aluAND(a, r uint8) (res, flags uint8) {
	flags = uint8(FH)
	res = a & r
	if res == 0 {
		flags |= uint8(FZ)
	}
	return
}

func aluRL(v, f uint8) (res, flags uint8) {
	res = (v << 1) | ((f >> 4) & 1)
	if res == 0 {
		flags |= uint8(FZ)
	}
	if v>>7 == 1 {
		flags |= uint8(FC)
	}
	return
}

func aluRR(v, f uint8) (res, flags uint8) {
	res = (v >> 1) | (f << 3)
	if v&1 == 1 {
		flags |= uint8(FC)
	}
	if res == 0 {
		flags |= uint8(FZ)
	}
	return
}

func aluSLA(v uint8) (res, flags uint8) {
	res = v << 1
	if v<<1 == 0 {
		flags |= uint8(FZ)
	}
	if v>>7 == 1 {
		flags |= uint8(FC)
	}
	return
}

func aluSRA(v uint8) (res, flags uint8) {
	res = (v >> 1) | (v & 0x80)
	if v&1 == 1 {
		flags |= uint8(FC)
	}
	if res == 0 {
		flags |= uint8(FZ)
	}
	return
}

func aluSRL(v uint8) (res, flags uint8) {
	res = (v >> 1)
	if v&1 == 1 {
		flags |= uint8(FC)
	}
	if res == 0 {
		flags |= uint8(FZ)
	}
	return
}

func aluSwap(v uint8) (res, flags uint8) {
	res = (v << 4) | (v >> 4)
	if res == 0 {
		flags = uint8(FZ)
	}
	return
}

func aluBit(bit int, v, f uint8) (flags uint8) {
	flags = uint8(FH) | (f & uint8(FC))
	if v&(1<<bit) == 0 {
		flags |= uint8(FZ)
	}
	return
}

func aluRes(bit int, v uint8) uint8 {
	v &= ^(v & (1 << bit))
	return v
}

func aluSet(bit int, v uint8) uint8 {
	v |= 1 << bit
	return v
}

func aluDAA(v, f uint8) (uint8, uint8) {
	f &= ^uint8(FZ)

	if f&uint8(FN) == 0 { // last op was addition
		if f&uint8(FC) == uint8(FC) || v > 0x99 {
			v += 0x60
			f |= uint8(FC)
		}
		if f&uint8(FH) == uint8(FH) || (v&0x0F) > 0x09 {
			v += 0x06
		}
	} else { // last op was subtraction
		if f&uint8(FC) == uint8(FC) {
			v -= 0x60
			f |= uint8(FC)
		}
		if f&uint8(FH) == uint8(FH) {
			v -= 0x06
		}
	}

	if v == 0 {
		f |= uint8(FZ)
	}
	return v, f & (^uint8(FH))
}
