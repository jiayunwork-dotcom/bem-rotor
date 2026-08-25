package bem

import "math"

func PrandtlTipLoss(blades int, tipRadius, r, phi float64) float64 {
	f := float64(blades) / 2.0 * (tipRadius - r) / (r * math.Sin(phi))
	if f < 1e-9 {
		f = 1e-9
	}
	return 2.0 / math.Pi * math.Acos(math.Exp(-f))
}
