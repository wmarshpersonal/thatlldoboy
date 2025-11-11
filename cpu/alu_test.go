package cpu

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// return 2s complement for v
func cmpl2(v uint8) uint8 {
	return ^v + 1
}

func Test_aluAddSigned(t *testing.T) {
	t.Run("0x00+1", func(t *testing.T) {
		var v uint8 = 0x00
		var s uint8 = 0x01
		v, adj := aluAddSigned(v, s)

		assert.EqualValues(t, 0x01, v)
		assert.EqualValues(t, 0, adj)
	})
	t.Run("0xFF+1 (overflow)", func(t *testing.T) {
		var v uint8 = 0xFF
		var s uint8 = 0x01
		v, adj := aluAddSigned(v, s)

		assert.EqualValues(t, 0x00, v)
		assert.EqualValues(t, 1, adj)
	})
	t.Run("0xFF+0", func(t *testing.T) {
		var v uint8 = 0xFF
		var s uint8 = 0x00
		v, adj := aluAddSigned(v, s)

		assert.EqualValues(t, 0xFF, v)
		assert.EqualValues(t, 0, adj)
	})
	t.Run("0x5-5", func(t *testing.T) {
		var v uint8 = 0x05
		var s uint8 = cmpl2(0x05)
		v, adj := aluAddSigned(v, s)

		assert.EqualValues(t, 0x00, v)
		assert.EqualValues(t, 0, adj)
	})
	t.Run("0x5-7 (underflow)", func(t *testing.T) {
		var v uint8 = 0x05
		var s uint8 = cmpl2(0x07)
		v, adj := aluAddSigned(v, s)

		assert.EqualValues(t, 0xFE, v)
		assert.EqualValues(t, cmpl2(1), adj)
	})
}
