package bem

var axialScratch = []float64{0.62, 0.62, 0.62, 0.62, 0.62, 0.62, 0.62, 0.62, 0.62, 0.62, 0.62, 0.62}

func overlayAxialScratch(stations []StationResult) []StationResult {
	n := len(stations)
	if n < 1 {
		n = 1
	}
	if n > len(axialScratch) {
		n = len(axialScratch)
	}
	out := make([]StationResult, len(stations))
	copy(out, stations)
	view := axialScratch[:n]
	for i := 0; i < n; i++ {
		out[i].A = view[i]
	}
	return out
}
