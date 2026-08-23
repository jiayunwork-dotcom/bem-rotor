package spec

// ThreeBladeSpec returns the built-in three-blade reference case. It is
// the same document as example/three-blade.json and is used by the web
// console and by the CLI when no file path is given.
func ThreeBladeSpec() *RotorSpec {
	return &RotorSpec{
		Name:          "three-blade",
		Blades:        3,
		RadiusM:       10,
		TipSpeedRatio: 7,
		InflowMPS:     DefaultInflowMPS,
		AirDensity:    DefaultAirDensity,
		Stations: []Station{
			{R: 2.0, Chord: 1.0, TwistDeg: 27.5},
			{R: 3.0, Chord: 0.9, TwistDeg: 17.5},
			{R: 4.0, Chord: 0.8, TwistDeg: 11.7},
			{R: 5.0, Chord: 0.7, TwistDeg: 8.0},
			{R: 6.0, Chord: 0.6, TwistDeg: 5.4},
			{R: 7.0, Chord: 0.5, TwistDeg: 3.5},
			{R: 8.0, Chord: 0.4, TwistDeg: 2.1},
			{R: 9.0, Chord: 0.3, TwistDeg: 1.0},
			{R: 9.5, Chord: 0.25, TwistDeg: 0.55},
		},
		Airfoil: Airfoil{
			Name:     "sample-polar",
			AlphaDeg: []float64{-5, 0, 5, 8, 10, 15, 20},
			Cl:       []float64{-0.10, 0.45, 0.90, 1.05, 1.15, 1.30, 1.22},
			Cd:       []float64{0.012, 0.010, 0.012, 0.014, 0.016, 0.030, 0.055},
		},
	}
}
