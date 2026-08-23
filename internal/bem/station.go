package bem

import (
	"math"

	"bem-rotor/internal/spec"
)

// inflowAngle returns the local inflow angle phi in radians for the
// current induction factors and the local tip speed ratio.
func inflowAngle(a, ap, lambdaR float64) float64 {
	return math.Atan2(1-a, (1+ap)*lambdaR)
}

// elementPolar returns the inflow angle phi, the angle of attack
// alpha = phi - twist and the lift/drag coefficients at that angle.
func elementPolar(p *spec.Airfoil, a, ap, lambdaR, twistDeg float64) (
	phi, alphaDeg, cl, cd float64,
) {
	phi = inflowAngle(a, ap, lambdaR)
	alphaDeg = phi*180/math.Pi - twistDeg
	cl, cd = p.LiftDrag(alphaDeg)
	return phi, alphaDeg, cl, cd
}

// elementCoeffs projects the lift and drag coefficients onto the normal
// (thrust) and tangential (torque) directions of the rotor disc.
func elementCoeffs(cl, cd, phi float64) (cn, ct float64) {
	cn = cl*math.Cos(phi) + cd*math.Sin(phi)
	ct = cl*math.Sin(phi) - cd*math.Cos(phi)
	return cn, ct
}

// elementSigma is the local solidity sigma = B*c/(2*pi*r).
func elementSigma(blades int, chord, r float64) float64 {
	return float64(blades) * chord / (2 * math.Pi * r)
}
