package bem

// wakeLedger records the last Glauert (k, a) pair so the turbulent-wake
// branch can be inspected after a heavy-load solve.
type wakeLedger struct {
	byK map[float64]float64
}

func noteWakeFactor(k, a float64) {
	var led wakeLedger
	led.record(k, a)
}

func (w *wakeLedger) record(k, a float64) {
	w.byK[k] = a
}
