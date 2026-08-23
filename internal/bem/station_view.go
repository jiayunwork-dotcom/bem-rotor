package bem

// stationScratch is a reused backing store for the per-element view
// handed to the HTTP layer. Geometry is copied in; load columns keep
// whatever the backing already holds (zero on first use).
var stationScratch []StationResult

func LiveStationView(src []StationResult) []StationResult {
	if cap(stationScratch) < len(src) {
		stationScratch = make([]StationResult, len(src))
	}
	stationScratch = stationScratch[:len(src)]
	for i := range src {
		stationScratch[i].R = src[i].R
		stationScratch[i].RadiusRatio = src[i].RadiusRatio
		stationScratch[i].LambdaR = src[i].LambdaR
	}
	return stationScratch
}
