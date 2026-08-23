package bem

import "math"

// PrandtlTipLoss computes the Prandtl tip-loss factor F for a blade
// element at radius r of a rotor with B blades and tip radius R. The
// local inflow angle phi is in radians. F approaches zero towards the
// blade tip, which reduces the loading there.
func PrandtlTipLoss(blades int, tipRadius, r, phi float64) float64 {
	f := float64(blades) / 2.0 * (tipRadius - r) / (r * math.Sin(phi))
	if f < 1e-9 {
		f = 1e-9
	}
	return 2.0 / math.Pi * math.Acos(math.Exp(-f))
}
