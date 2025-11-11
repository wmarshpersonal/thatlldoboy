package cpu

// Hi gets the high byte of the 16-bit value
func Hi(v uint16) uint8 { return uint8(v >> 8) }

// Lo gets the low byte of the 16-bit value
func Lo(v uint16) uint8 { return uint8(v & 0xFF) }

// Mk16 creates a 16-bit value from the high and low values supplied.
func Mk16(hi, lo uint8) uint16 {
	return uint16(hi)<<8 | uint16(lo)
}

// Increments two 16-bit values as if they were a single 16-bit value
func Inc16(hi, lo *uint8) {
	var v16 = Mk16(*hi, *lo)
	v16++
	*hi, *lo = Hi(v16), Lo(v16)
}

// Decrements two 16-bit values as if they were a single 16-bit value
func Dec16(hi, lo *uint8) {
	var v16 = Mk16(*hi, *lo)
	v16--
	*hi, *lo = Hi(v16), Lo(v16)
}
