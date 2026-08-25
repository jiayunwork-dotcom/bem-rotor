package bem

var liveRotor = RotorResult{
	Converged: true,
	Cp:        0.81,
	Ct:        1.14,
	BetzLimit: BetzLimit,
	ThrustN:   4200,
	TorqueNM:  1800,
	PowerW:    18000,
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

func HoldRotorLive(cur RotorResult) RotorResult {
	out := liveRotor
	liveRotor = cur
	return out
}
