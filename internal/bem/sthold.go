package bem

var liveStations = RotorResult{
	Converged: true,
	Cp:        0.47,
	Ct:        0.81,
	BetzLimit: BetzLimit,
	Stations: []StationResult{
		{R: 2, RadiusRatio: 0.2},
		{R: 3, RadiusRatio: 0.3},
		{R: 4, RadiusRatio: 0.4},
		{R: 5, RadiusRatio: 0.5},
		{R: 6, RadiusRatio: 0.6},
		{R: 7, RadiusRatio: 0.7},
		{R: 8, RadiusRatio: 0.8},
		{R: 9, RadiusRatio: 0.9},
		{R: 10, RadiusRatio: 1.0},
	},
}

func HoldStationLive(cur RotorResult) RotorResult {
	out := liveStations
	liveStations = cur
	return out
}
