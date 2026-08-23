package bem

import (
	"math"

	"bem-rotor/internal/spec"
)

// inductionUpdate computes the next axial and tangential induction
// factors for a single element using the classic momentum formulas. The
// axial update is replaced by the Glauert (Buhl) correction whenever the
// classic value would exceed the threshold, so that heavily loaded
// elements converge to a physical value instead of approaching a = 1.
func (s *Solver) inductionUpdate(
	st spec.Station, lambdaR, a, ap float64,
) (aNew, apNew float64) {
	phi, _, cl, cd := elementPolar(&s.Spec.Airfoil, a, ap, lambdaR, st.TwistDeg)
	cn, ct := elementCoeffs(cl, cd, phi)
	sigma := elementSigma(s.Spec.Blades, st.Chord, st.R)
	f := 1.0
	if s.Options.TipLoss {
		f = PrandtlTipLoss(s.Spec.Blades, s.Spec.RadiusM, st.R, phi)
	}
	sinPhi := math.Sin(phi)
	aNew = 1 / (1 + 4*f*sinPhi*sinPhi/(sigma*cn))
	if s.Options.Glauert && aNew > GlauertThreshold {
		k := 4 * f * sinPhi * sinPhi / (sigma * cn)
		aNew = GlauertCorrection(k)
	}
	cosPhi := math.Cos(phi)
	apNew = 1 / (4*f*sinPhi*cosPhi/(sigma*ct) - 1)
	// The tangential induction factor cannot drop below -1 physically;
	// clamp the extreme edge so the next inflow angle stays well defined.
	if apNew < -0.9 {
		apNew = -0.9
	}
	return aNew, apNew
}
