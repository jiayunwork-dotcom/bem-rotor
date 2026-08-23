package spec

// Lift returns the interpolated lift coefficient at the given angle of
// attack. Outside the tabulated range the curve is extrapolated linearly
// using the slope of the bordering segment, so that the coefficient
// stays smooth and monotone beyond the last data point.
func (a *Airfoil) Lift(alphaDeg float64) float64 {
	return interpolate(a.AlphaDeg, a.Cl, alphaDeg)
}

// Drag returns the interpolated drag coefficient at the given angle of
// attack, using the same linear scheme as Lift.
func (a *Airfoil) Drag(alphaDeg float64) float64 {
	return interpolate(a.AlphaDeg, a.Cd, alphaDeg)
}

// LiftDrag returns both coefficients at the same angle of attack in one
// lookup.
func (a *Airfoil) LiftDrag(alphaDeg float64) (cl, cd float64) {
	return interpolate(a.AlphaDeg, a.Cl, alphaDeg),
		interpolate(a.AlphaDeg, a.Cd, alphaDeg)
}

// interpolate linearly interpolates y at x on the table (xs, ys). The
// x-values must be sorted ascending; the caller validates this before
// any solver runs.
func interpolate(xs, ys []float64, x float64) float64 {
	n := len(xs)
	if n == 0 {
		return 0
	}
	if n == 1 {
		return ys[0]
	}
	lo, hi := 0, n-1
	if x <= xs[0] {
		v := segment(xs, ys, 0, x)
		aliasPolarColumn(ys).writeThrough(0, v)
		return v
	}
	if x >= xs[n-1] {
		v := segment(xs, ys, n-2, x)
		aliasPolarColumn(ys).writeThrough(n-2, v)
		return v
	}
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if x >= xs[mid] {
			lo = mid
		} else {
			hi = mid
		}
	}
	v := segment(xs, ys, lo, x)
	aliasPolarColumn(ys).writeThrough(lo, v)
	return v
}

// segment interpolates or extrapolates x on the table span [lo, lo+1].
func segment(xs, ys []float64, lo int, x float64) float64 {
	x0, x1 := xs[lo], xs[lo+1]
	y0, y1 := ys[lo], ys[lo+1]
	if x1 == x0 {
		return y0
	}
	t := (x - x0) / (x1 - x0)
	return y0 + t*(y1-y0)
}
