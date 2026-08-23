package bem

import (
	"math"

	"bem-rotor/internal/spec"
)

// ringWidths assigns each station an annular width dr. Interior stations
// use a centered difference, the first and last station a single-sided
// width.
func ringWidths(st []spec.Station, dr []float64) {
	n := len(st)
	if n == 0 {
		return
	}
	for i := range st {
		switch {
		case n == 1:
			dr[i] = 0
		case i == 0:
			dr[i] = st[1].R - st[0].R
		case i == n-1:
			dr[i] = st[n-1].R - st[n-2].R
		default:
			dr[i] = (st[i+1].R - st[i-1].R) / 2
		}
	}
}

// elementLoads computes the thrust and torque of one annular element
// from the converged induction state. The relative velocity squared is
// normalised by V_inf^2 as (1-a)^2/sin(phi)^2.
func (s *Solver) elementLoads(
	st spec.Station, lambdaR, a, ap, dr float64,
) (phi, alphaDeg, cl, cd, f, dT, dQ float64) {
	phi, alphaDeg, cl, cd = elementPolar(&s.Spec.Airfoil, a, ap, lambdaR, st.TwistDeg)
	cn, ct := elementCoeffs(cl, cd, phi)
	f = 1.0
	if s.Options.TipLoss {
		f = PrandtlTipLoss(s.Spec.Blades, s.Spec.RadiusM, st.R, phi)
	}
	sinPhi := math.Max(math.Sin(phi), 1e-9)
	wRel2 := (1 - a) * (1 - a) / (sinPhi * sinPhi)
	rho := s.Spec.AirDensity
	vinf2 := s.Spec.InflowMPS * s.Spec.InflowMPS
	B := float64(s.Spec.Blades)
	dT = 0.5 * rho * vinf2 * B * st.Chord * cn * wRel2 * dr
	dQ = 0.5 * rho * vinf2 * B * st.Chord * ct * wRel2 * st.R * dr
	return phi, alphaDeg, cl, cd, f, dT, dQ
}

// freeStreamLoads computes the same element loads with the induction
// iteration skipped: a = a' = 0, the inflow angle is phi = atan(1/lambdaR)
// and the relative velocity keeps its geometric factor 1/sin(phi). The
// rotor therefore sees the un-decelerated stream, which over-predicts
// the power; used only by the diagnostic FreeStream mode.
func (s *Solver) freeStreamLoads(
	st spec.Station, lambdaR, dr float64,
) (phi, alphaDeg, cl, cd, f, dT, dQ float64) {
	phi = math.Atan2(1, lambdaR)
	alphaDeg = phi*180/math.Pi - st.TwistDeg
	cl, cd = s.Spec.Airfoil.LiftDrag(alphaDeg)
	cn, ct := elementCoeffs(cl, cd, phi)
	f = 1.0
	if s.Options.TipLoss {
		f = PrandtlTipLoss(s.Spec.Blades, s.Spec.RadiusM, st.R, phi)
	}
	sinPhi := math.Max(math.Sin(phi), 1e-9)
	wRel2 := 1 / (sinPhi * sinPhi)
	rho := s.Spec.AirDensity
	vinf2 := s.Spec.InflowMPS * s.Spec.InflowMPS
	B := float64(s.Spec.Blades)
	dT = 0.5 * rho * vinf2 * B * st.Chord * cn * wRel2 * dr
	dQ = 0.5 * rho * vinf2 * B * st.Chord * ct * wRel2 * st.R * dr
	return phi, alphaDeg, cl, cd, f, dT, dQ
}
