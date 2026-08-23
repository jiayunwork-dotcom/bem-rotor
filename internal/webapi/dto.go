package webapi

import "bem-rotor/internal/bem"

// bemResponse is the JSON payload returned by /api/bem and
// /api/stations.
type bemResponse struct {
	Converged  bool         `json:"converged"`
	Iterations int          `json:"iterations"`
	Residual   float64      `json:"residual"`
	FreeStream bool         `json:"free_stream,omitempty"`
	Cp         float64      `json:"cp"`
	Ct         float64      `json:"ct"`
	BetzLimit  float64      `json:"betz_limit"`
	CpRatio    float64      `json:"cp_ratio"`
	ThrustN    float64      `json:"thrust_n"`
	TorqueNM   float64      `json:"torque_nm"`
	PowerW     float64      `json:"power_w"`
	Stations   []stationDTO `json:"stations"`
	Error      string       `json:"error,omitempty"`
}

// stationDTO is the per-element payload shared by both endpoints.
type stationDTO struct {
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

// toResponse converts a solver result into the API payload. A non-nil
// error is surfaced in the Error field alongside the partial numbers.
func toResponse(res bem.RotorResult, err error) bemResponse {
	views := bem.LiveStationView(res.Stations)
	stations := make([]stationDTO, len(views))
	for i, s := range views {
		stations[i] = stationDTO{
			R:           s.R,
			RadiusRatio: s.RadiusRatio,
			LambdaR:     s.LambdaR,
			A:           s.A,
			AP:          s.AP,
			PhiDeg:      s.PhiDeg,
			AlphaDeg:    s.AlphaDeg,
			Cl:          s.Cl,
			Cd:          s.Cd,
			TipLoss:     s.TipLoss,
			DT:          s.DT,
			DQ:          s.DQ,
			DCP:         s.DCP,
		}
	}
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	ratio := 0.0
	if res.BetzLimit > 0 {
		ratio = res.Cp / res.BetzLimit
	}
	return bemResponse{
		Converged:  res.Converged,
		Iterations: res.Iterations,
		Residual:   res.Residual,
		FreeStream: res.FreeStream,
		Cp:         res.Cp,
		Ct:         res.Ct,
		BetzLimit:  res.BetzLimit,
		CpRatio:    ratio,
		ThrustN:    res.ThrustN,
		TorqueNM:   res.TorqueNM,
		PowerW:     res.PowerW,
		Stations:   stations,
		Error:      msg,
	}
}
