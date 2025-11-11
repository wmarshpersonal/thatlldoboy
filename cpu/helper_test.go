package cpu

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHi(t *testing.T) {
	assert.Equal(t, uint8(0x00), Hi(0x0000))
	assert.Equal(t, uint8(0xBE), Hi(0xBEEF))
}

func TestLo(t *testing.T) {
	assert.Equal(t, uint8(0x00), Lo(0x0000))
	assert.Equal(t, uint8(0xEF), Lo(0xBEEF))
}

func TestMk16(t *testing.T) {
	t.Run("0x0000", func(t *testing.T) {
		assert.Equal(t, uint16(0x0000), Mk16(0x00, 0x00))
	})
	t.Run("0xBEEF", func(t *testing.T) {
		assert.Equal(t, uint16(0xBEEF), Mk16(0xBE, 0xEF))
	})
}

func TestInc16(t *testing.T) {
	t.Run("0x0000", func(t *testing.T) {
		var (
			hi uint8 = 0x00
			lo uint8 = 0x00
		)
		Inc16(&hi, &lo)
		assert.Equal(t, uint16(0x0001), uint16(hi)<<8|uint16(lo))
	})
	t.Run("0x00FF", func(t *testing.T) {
		var (
			hi uint8 = 0x00
			lo uint8 = 0xFF
		)
		Inc16(&hi, &lo)
		assert.Equal(t, uint16(0x0100), uint16(hi)<<8|uint16(lo))
	})
}

func TestDec16(t *testing.T) {
	t.Run("0x0001", func(t *testing.T) {
		var (
			hi uint8 = 0x00
			lo uint8 = 0x01
		)
		Dec16(&hi, &lo)
		assert.Equal(t, uint16(0x0000), uint16(hi)<<8|uint16(lo))
	})
	t.Run("0x0100", func(t *testing.T) {
		var (
			hi uint8 = 0x01
			lo uint8 = 0x00
		)
		Dec16(&hi, &lo)
		assert.Equal(t, uint16(0x00FF), uint16(hi)<<8|uint16(lo))
	})
}
