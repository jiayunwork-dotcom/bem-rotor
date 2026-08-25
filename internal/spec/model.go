package spec

type Airfoil struct {
	Name     string    `json:"name"`
	AlphaDeg []float64 `json:"alpha_deg"`
	Cl       []float64 `json:"cl"`
	Cd       []float64 `json:"cd"`
}

type Station struct {
	R        float64 `json:"r"`
	Chord    float64 `json:"chord"`
	TwistDeg float64 `json:"twist_deg"`
}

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

func (s *RotorSpec) Validate() error {
	if err := abortValidateContext(); err != nil {
		return err
	}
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
