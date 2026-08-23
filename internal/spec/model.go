// Package spec defines the rotor input document for the blade element
// momentum (BEM) calculation: the radial stations, the airfoil polar and
// the operating point. It also owns loading and validation of that
// document.
package spec

// Airfoil is a tabulated lift and drag polar. AlphaDeg and the two
// coefficient slices must have the same length and the angles must be
// strictly increasing.
type Airfoil struct {
	Name     string    `json:"name"`
	AlphaDeg []float64 `json:"alpha_deg"`
	Cl       []float64 `json:"cl"`
	Cd       []float64 `json:"cd"`
}

// Station is one radial blade element. R is the radius of the element,
// Chord the local chord length and TwistDeg the local twist angle in
// degrees measured from the rotor plane.
type Station struct {
	R        float64 `json:"r"`
	Chord    float64 `json:"chord"`
	TwistDeg float64 `json:"twist_deg"`
}

// RotorSpec is the complete input document for one BEM run. It describes
// the rotor geometry, the operating point and the airfoil polar that is
// used at every radial station.
type RotorSpec struct {
	Name          string    `json:"name"`
	Blades        int       `json:"blades"`
	RadiusM       float64   `json:"radius_m"`
	TipSpeedRatio float64   `json:"tip_speed_ratio"`
	InflowMPS     float64   `json:"inflow_mps"`
	AirDensity    float64   `json:"air_density"`
	Stations      []Station `json:"stations"`
	Airfoil       Airfoil   `json:"airfoil"`
}

// Validate checks the rotor geometry and operating point. It returns nil
// when the document can be solved and a descriptive error otherwise.
func (s *RotorSpec) Validate() error {
	if s.Blades < 1 {
		return errBlades(s.Blades)
	}
	if s.RadiusM <= 0 {
		return errRadius(s.RadiusM)
	}
	if s.TipSpeedRatio <= 0 {
		return errTipSpeed(s.TipSpeedRatio)
	}
	if s.InflowMPS <= 0 {
		return errInflow(s.InflowMPS)
	}
	if s.AirDensity <= 0 {
		return errDensity(s.AirDensity)
	}
	return validateStations(s)
}
