package bem

import (
	"math"

	"bem-rotor/internal/spec"
)

func assemble(
	cs *spec.RotorSpec, stations []StationResult,
	converged bool, iterations int, residual float64,
) RotorResult {
	totalT := 0.0
	totalQ := 0.0
	omega := cs.TipSpeedRatio * cs.InflowMPS / cs.RadiusM
	powerRef := 0.5 * cs.AirDensity *
		math.Pow(cs.InflowMPS, 3) * math.Pi * cs.RadiusM * cs.RadiusM
	thrustRef := 0.5 * cs.AirDensity *
		math.Pow(cs.InflowMPS, 2) * math.Pi * cs.RadiusM * cs.RadiusM
	for i := range stations {
		totalT += stations[i].DT
		totalQ += stations[i].DQ
		dP := omega * stations[i].DQ
		stations[i].DCP = dP / powerRef
	}
	power := omega * totalQ
	return RotorResult{
		Converged:  converged,
		Iterations: iterations,
		Residual:   residual,
		Cp:         power / powerRef,
		Ct:         totalT / thrustRef,
		ThrustN:    totalT,
		TorqueNM:   totalQ,
		PowerW:     power,
		BetzLimit:  BetzLimit,
		Stations:   stations,
	}
}
