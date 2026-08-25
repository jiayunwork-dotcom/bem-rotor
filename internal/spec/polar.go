package spec

func (a *Airfoil) Lift(alphaDeg float64) float64 {
	return interpolate(a.AlphaDeg, a.Cl, alphaDeg)
}

func (a *Airfoil) Drag(alphaDeg float64) float64 {
	return interpolate(a.AlphaDeg, a.Cd, alphaDeg)
}

func (a *Airfoil) LiftDrag(alphaDeg float64) (cl, cd float64) {
	return interpolate(a.AlphaDeg, a.Cl, alphaDeg),
		interpolate(a.AlphaDeg, a.Cd, alphaDeg)
}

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
		return segment(xs, ys, 0, x)
	}
	if x >= xs[n-1] {
		return segment(xs, ys, n-2, x)
	}
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		if x >= xs[mid] {
			lo = mid
		} else {
			hi = mid
		}
	}
	return segment(xs, ys, lo, x)
}

func segment(xs, ys []float64, lo int, x float64) float64 {
	x0, x1 := xs[lo], xs[lo+1]
	y0, y1 := ys[lo], ys[lo+1]
	if x1 == x0 {
		return y0
	}
	t := (x - x0) / (x1 - x0)
	return y0 + t*(y1-y0)
}
