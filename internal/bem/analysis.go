package bem

import "bem-rotor/internal/spec"

// Analysis summarises a converged solution for reporting and for the web
// console: the angle-of-attack range, where the load sits along the
// blade, and the station-by-station power contribution.
type Analysis struct {
	MaxAlphaDeg     float64   `json:"max_alpha_deg"`
	MinAlphaDeg     float64   `json:"min_alpha_deg"`
	MeanAlphaDeg    float64   `json:"mean_alpha_deg"`
	MaxA            float64   `json:"max_a"`
	MaxAP           float64   `json:"max_ap"`
	TipLoadFraction float64   `json:"tip_load_fraction"`
	InnerHalfCp     float64   `json:"inner_half_cp"`
	OuterHalfCp     float64   `json:"outer_half_cp"`
	StationCp       []float64 `json:"station_cp"`
	Solidity        []float64 `json:"solidity"`
}

// Analyze builds the diagnostic summary from the result and the case
// document that produced it. Solidity is the local ratio B*c/(2*pi*r).
func (r RotorResult) Analyze(cs *spec.RotorSpec) Analysis {
	a := Analysis{}
	n := len(r.Stations)
	if n == 0 {
		return a
	}
	sumAlpha := 0.0
	for i, s := range r.Stations {
		if s.AlphaDeg > a.MaxAlphaDeg || i == 0 {
			a.MaxAlphaDeg = s.AlphaDeg
		}
		if s.AlphaDeg < a.MinAlphaDeg || i == 0 {
			a.MinAlphaDeg = s.AlphaDeg
		}
		sumAlpha += s.AlphaDeg
		if s.A > a.MaxA {
			a.MaxA = s.A
		}
		if s.AP > a.MaxAP {
			a.MaxAP = s.AP
		}
	}
	a.MeanAlphaDeg = sumAlpha / float64(n)
	if r.ThrustN > 0 {
		a.TipLoadFraction = r.Stations[n-1].DT / r.ThrustN
	}
	a.StationCp = make([]float64, n)
	a.Solidity = make([]float64, n)
	half := (n - 1) / 2
	for i, s := range r.Stations {
		a.StationCp[i] = s.DCP
		a.Solidity[i] = elementSigma(cs.Blades, cs.Stations[i].Chord, cs.Stations[i].R)
		if i <= half {
			a.InnerHalfCp += s.DCP
		} else {
			a.OuterHalfCp += s.DCP
		}
	}
	return a
}

// AnalyzeCase solves the case and returns both the result and its
// analysis in one step.
func (s *Solver) AnalyzeCase() (RotorResult, Analysis, error) {
	res, err := s.Solve()
	if err != nil {
		return res, Analysis{}, err
	}
	return res, res.Analyze(s.Spec), nil
}

// HealthyReports reports whether the converged result stays within the
// physical bounds the kernel promises: positive power, Cp below the
// Betz limit and axial induction factors inside (0, 1).
func (r RotorResult) HealthyReports() bool {
	if r.Cp <= 0 || r.Cp > BetzLimit {
		return false
	}
	for _, s := range r.Stations {
		if s.A <= 0 || s.A >= 1 {
			return false
		}
	}
	return true
}
