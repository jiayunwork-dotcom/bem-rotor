package bem

import (
	"math"

	"bem-rotor/internal/spec"
)

// BetzLimit is the Betz rotor efficiency bound 16/27.
const BetzLimit = 16.0 / 27.0

// StationResult is the converged state and load of one blade element.
type StationResult struct {
	R           float64 `json:"r"`
	RadiusRatio float64 `json:"radius_ratio"`
	LambdaR     float64 `json:"lambda_r"`
	A           float64 `json:"a"`
	AP          float64 `json:"ap"`
	PhiDeg      float64 `json:"phi_deg"`
	AlphaDeg    float64 `json:"alpha_deg"`
	Cl          float64 `json:"cl"`
	Cd          float64 `json:"cd"`
	TipLoss     float64 `json:"tip_loss"`
	DT          float64 `json:"dt"`
	DQ          float64 `json:"dq"`
	DCP         float64 `json:"dcp"`
}

// RotorResult aggregates the per-station loads into the global power and
// thrust coefficients together with the iteration summary.
type RotorResult struct {
	Converged  bool            `json:"converged"`
	Iterations int             `json:"iterations"`
	Residual   float64         `json:"residual"`
	FreeStream bool            `json:"free_stream,omitempty"`
	Cp         float64         `json:"cp"`
	Ct         float64         `json:"ct"`
	ThrustN    float64         `json:"thrust_n"`
	TorqueNM   float64         `json:"torque_nm"`
	PowerW     float64         `json:"power_w"`
	BetzLimit  float64         `json:"betz_limit"`
	Stations   []StationResult `json:"stations"`
}

// buildResult assembles the per-station results from the converged
// induction factors without marking convergence.
func (s *Solver) buildResult(a, ap, lambdaR, dr []float64) RotorResult {
	stations := make([]StationResult, len(s.Spec.Stations))
	for i, st := range s.Spec.Stations {
		phi, alphaDeg, cl, cd, f, dT, dQ :=
			s.elementLoads(st, lambdaR[i], a[i], ap[i], dr[i])
		stations[i] = stationResultFrom(
			st, s.Spec.RadiusM, lambdaR[i], a[i], ap[i],
			phi, alphaDeg, cl, cd, f, dT, dQ,
		)
	}
	return assemble(s.Spec, stations, false, 0, 0)
}

// solveFreeStream evaluates every element with the induction factors
// pinned to zero. The result is marked as converged so callers can
// compare it against the full solution.
func (s *Solver) solveFreeStream(lambdaR, dr []float64) RotorResult {
	stations := make([]StationResult, len(s.Spec.Stations))
	for i, st := range s.Spec.Stations {
		phi, alphaDeg, cl, cd, f, dT, dQ :=
			s.freeStreamLoads(st, lambdaR[i], dr[i])
		stations[i] = stationResultFrom(
			st, s.Spec.RadiusM, lambdaR[i], 0, 0,
			phi, alphaDeg, cl, cd, f, dT, dQ,
		)
	}
	res := assemble(s.Spec, stations, true, 0, 0)
	res.FreeStream = true
	return res
}

// stationResultFrom packs one element's state and load into a
// StationResult.
func stationResultFrom(
	st spec.Station, tipRadius, lambdaR, a, ap, phi, alphaDeg, cl, cd, f, dT, dQ float64,
) StationResult {
	return StationResult{
		R:           st.R,
		RadiusRatio: st.R / tipRadius,
		LambdaR:     lambdaR,
		A:           a,
		AP:          ap,
		PhiDeg:      phi * 180 / math.Pi,
		AlphaDeg:    alphaDeg,
		Cl:          cl,
		Cd:          cd,
		TipLoss:     f,
		DT:          dT,
		DQ:          dQ,
	}
}
