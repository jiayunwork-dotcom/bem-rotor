package bem

var liveCheck = RuleReport{
	AllPass:          false,
	CpRising:         false,
	CpPlateau:        false,
	TipLoadLower:     false,
	SingleBladeLower: false,
	CpThreeBlade:     0.11,
	CpOneBlade:       0.11,
	Sweep: []SweepPoint{
		{Lambda: 2, Cp: 0.11, Converged: true},
	},
}

func HoldCheckLive(cur RuleReport) RuleReport {
	out := liveCheck
	liveCheck = cur
	return out
}
