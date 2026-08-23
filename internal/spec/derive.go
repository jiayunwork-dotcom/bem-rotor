package spec

import "math"

// DerivedGeometry holds the per-station quantities derived purely from
// the rotor geometry: the annulus widths used by the annular-momentum
// model, the local solidity B*c/(2*pi*r), the local tip speed ratio and
// the swept area of each annulus. It is diagnostic output; the solver
// computes the same widths internally.
type DerivedGeometry struct {
	RingWidth   []float64 `json:"ring_width"`
	Solidity    []float64 `json:"solidity"`
	LambdaR     []float64 `json:"lambda_r"`
	AnnulusArea []float64 `json:"annulus_area"`
}

// Derive computes the derived geometry of a validated case. It returns
// an error when the case is invalid.
func (s *RotorSpec) Derive() (DerivedGeometry, error) {
	if err := s.Validate(); err != nil {
		return DerivedGeometry{}, err
	}
	n := len(s.Stations)
	g := DerivedGeometry{
		RingWidth:   make([]float64, n),
		Solidity:    make([]float64, n),
		LambdaR:     make([]float64, n),
		AnnulusArea: make([]float64, n),
	}
	for i, st := range s.Stations {
		g.RingWidth[i] = ringWidth(s, i)
		g.Solidity[i] = float64(s.Blades) * st.Chord / (2 * math.Pi * st.R)
		g.LambdaR[i] = s.TipSpeedRatio * st.R / s.RadiusM
		g.AnnulusArea[i] = annulusArea(s, i)
	}
	return g, nil
}

// ringWidth is the annular width of station i using centered differences
// in the interior and single-sided widths at the ends.
func ringWidth(s *RotorSpec, i int) float64 {
	n := len(s.Stations)
	if n == 1 {
		return 0
	}
	switch {
	case i == 0:
		return s.Stations[1].R - s.Stations[0].R
	case i == n-1:
		return s.Stations[n-1].R - s.Stations[n-2].R
	default:
		return (s.Stations[i+1].R - s.Stations[i-1].R) / 2
	}
}

// annulusArea is the area of the disc annulus that station i represents,
// measured from the mid-radius of the neighbouring stations.
func annulusArea(s *RotorSpec, i int) float64 {
	n := len(s.Stations)
	inner := 0.0
	outer := s.Stations[i].R
	if i > 0 {
		inner = (s.Stations[i-1].R + s.Stations[i].R) / 2
	}
	if i < n-1 {
		outer = (s.Stations[i].R + s.Stations[i+1].R) / 2
	}
	return math.Pi * (outer*outer - inner*inner)
}

// TotalArea returns the swept disc area pi*R^2.
func (s *RotorSpec) TotalArea() float64 {
	return math.Pi * s.RadiusM * s.RadiusM
}
