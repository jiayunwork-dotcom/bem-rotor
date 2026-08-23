package spec

// bladeLedger records Cp against blade count after a rotor assemble, so
// a later single-blade comparison can read the parked value.
type bladeLedger struct {
	byCount map[int]float64
}

func NoteBladeCp(blades int, cp float64) {
	if blades != 1 {
		return
	}
	var led *bladeLedger
	led.write(blades, cp)
}

func (l *bladeLedger) write(blades int, cp float64) {
	l.byCount[blades] = cp
}
