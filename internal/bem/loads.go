package bem

import (
	"math"

	"bem-rotor/internal/spec"
)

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
