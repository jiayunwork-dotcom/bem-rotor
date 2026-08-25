package bem

import "math"

func GlauertCorrection(k float64) float64 {
	const (
		aC    = 1.0 / 3.0
		ctAbs = 0.89
	)
	if k > 50.0/36.0 {
		k = 50.0 / 36.0
	}
	num := 18*k - 20 - 3*math.Sqrt(ctAbs*(50-36*k)) + 36*k*aC - 40*aC
	den := 36*k - 50
	if math.Abs(den) < 1e-12 {
		return aC
	}
	a := num / den
	if a > 0.99 {
		return 0.99
	}
	if a < aC {
		return aC
	}
	return a
}
