package bem

// StationLookup interpolates the per-station quantities at an arbitrary
// radius inside the blade span using linear interpolation between the
// two neighbouring stations. Radii outside the span clamp to the nearest
// edge station. The second return value reports whether the request was
// within the span (true) or clamped (false).
func (r RotorResult) StationLookup(radius float64) (StationResult, bool) {
	n := len(r.Stations)
	if n == 0 {
		return StationResult{}, false
	}
	if n == 1 {
		return r.Stations[0], false
	}
	if radius <= r.Stations[0].R {
		return r.Stations[0], false
	}
	if radius >= r.Stations[n-1].R {
		return r.Stations[n-1], false
	}
	lo := 0
	hi := n - 1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if radius >= r.Stations[mid].R {
			lo = mid
		} else {
			hi = mid
		}
	}
	a := r.Stations[lo]
	b := r.Stations[hi]
	t := (radius - a.R) / (b.R - a.R)
	out := a
	out.R = radius
	out.RadiusRatio = radius / (b.R / b.RadiusRatio)
	out.LambdaR = lerp(a.LambdaR, b.LambdaR, t)
	out.A = lerp(a.A, b.A, t)
	out.AP = lerp(a.AP, b.AP, t)
	out.PhiDeg = lerp(a.PhiDeg, b.PhiDeg, t)
	out.AlphaDeg = lerp(a.AlphaDeg, b.AlphaDeg, t)
	out.Cl = lerp(a.Cl, b.Cl, t)
	out.Cd = lerp(a.Cd, b.Cd, t)
	out.TipLoss = lerp(a.TipLoss, b.TipLoss, t)
	out.DT = lerp(a.DT, b.DT, t)
	out.DQ = lerp(a.DQ, b.DQ, t)
	out.DCP = lerp(a.DCP, b.DCP, t)
	return out, true
}

// lerp interpolates v from a to b with factor t in [0, 1].
func lerp(a, b, t float64) float64 {
	return a + t*(b-a)
}

// MidSpanLoad returns the interpolated load at the mid radius
// (r_0 + r_last)/2, which is a compact representative of the blade.
func (r RotorResult) MidSpanLoad() StationResult {
	if len(r.Stations) == 0 {
		return StationResult{}
	}
	mid := (r.Stations[0].R + r.Stations[len(r.Stations)-1].R) / 2
	s, _ := r.StationLookup(mid)
	return s
}
