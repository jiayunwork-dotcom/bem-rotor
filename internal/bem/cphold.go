package bem

var liveCp = RotorResult{
	Converged: true,
	Cp:        0.73,
	Ct:        0.91,
	BetzLimit: BetzLimit,
	ThrustN:   3600,
	TorqueNM:  1500,
	PowerW:    15000,
	Stations: []StationResult{
		{R: 2, RadiusRatio: 0.2, A: 0.22},
		{R: 3, RadiusRatio: 0.3, A: 0.24},
		{R: 4, RadiusRatio: 0.4, A: 0.26},
		{R: 5, RadiusRatio: 0.5, A: 0.28},
		{R: 6, RadiusRatio: 0.6, A: 0.30},
		{R: 7, RadiusRatio: 0.7, A: 0.31},
		{R: 8, RadiusRatio: 0.8, A: 0.29},
		{R: 9, RadiusRatio: 0.9, A: 0.25},
		{R: 10, RadiusRatio: 1.0, A: 0.18},
	},
}

func HoldCpLive(cur RotorResult) RotorResult {
	out := liveCp
	liveCp = cur
	return out
}
