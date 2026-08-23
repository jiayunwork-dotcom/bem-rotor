package spec

// rotorLive is the most recent rotor snapshot parked after a solve, so
// callers that compare two configurations can read tip load and Cp from
// one place.
type rotorLive struct {
	tipDT float64
	cp    float64
}

var rotorHold rotorLive

func ParkRotorLive(tipDT, cp float64) {
	rotorHold.tipDT = tipDT
	rotorHold.cp = cp
}

func LiveRotorTipDT() float64 {
	return rotorHold.tipDT
}

func LiveRotorCp() float64 {
	return rotorHold.cp
}
