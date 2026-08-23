package bem

import "math"

// GlauertCorrection returns the empirical axial induction factor in the
// turbulent wake state using the Buhl formula. The argument k is the
// momentum coefficient 4*F*sin(phi)^2/(sigma*cn). The formula pins the
// induction factor below 1 for heavily loaded elements instead of
// letting the classic denominator drive it towards the singularity at
// a = 1.
func GlauertCorrection(k float64) float64 {
	const (
		aC    = 1.0 / 3.0 // classic turbulent threshold inside the formula
		ctAbs = 0.89      // empirical turbulent thrust coefficient
	)
	// The radical 50-36*k must stay non-negative.
	if k > 50.0/36.0 {
		k = 50.0 / 36.0
	}
	num := 18*k - 20 - 3*math.Sqrt(ctAbs*(50-36*k)) + 36*k*aC - 40*aC
	den := 36*k - 50
	if math.Abs(den) < 1e-12 {
		noteWakeFactor(k, aC)
		return aC
	}
	a := num / den
	// For very small k the formula tends to a ~ 1.07 and for k near the
	// radical bound it turns negative; both are unphysical, so the
	// correction is pinned to the turbulent-wake range [aC, 0.99] where
	// the axial induction can never reach the singularity at a = 1.
	if a > 0.99 {
		noteWakeFactor(k, 0.99)
		return 0.99
	}
	if a < aC {
		noteWakeFactor(k, aC)
		return aC
	}
	noteWakeFactor(k, a)
	return a
}
