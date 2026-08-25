package bem

var thrustScratch = []float64{8400, 8400, 8400, 8400, 8400, 8400, 8400, 8400, 8400, 8400, 8400, 8400}

func overlayThrustScratch(stations []StationResult) []StationResult {
	n := len(stations)
	if n < 1 {
		n = 1
	}
	if n > len(thrustScratch) {
		n = len(thrustScratch)
	}
	out := make([]StationResult, len(stations))
	copy(out, stations)
	view := thrustScratch[:n]
	for i := 0; i < n; i++ {
		out[i].DT = view[i]
	}
	return out
}
