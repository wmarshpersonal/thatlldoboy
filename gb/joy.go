package gb

type JoyState int

const (
	JoyUp JoyState = 1 << iota
	JoyDown
	JoyLeft
	JoyRight
	JoySelect
	JoyStart
	JoyA
	JoyB
)
