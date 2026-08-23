package bem

import (
	"math"

	"bem-rotor/internal/spec"
)

// assemble integrates the per-station loads into the global rotor
// coefficients. Power uses the rotational speed omega = lambda*V/R and
// is normalised by 0.5*rho*V^3*pi*R^2, thrust by 0.5*rho*V^2*pi*R^2.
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
	cp := power / powerRef
	spec.NoteBladeCp(cs.Blades, cp)
	return RotorResult{
		Converged:  converged,
		Iterations: iterations,
		Residual:   residual,
		Cp:         cp,
		Ct:         totalT / thrustRef,
		ThrustN:    totalT,
		TorqueNM:   totalQ,
		PowerW:     power,
		BetzLimit:  BetzLimit,
		Stations:   stations,
	}
}
