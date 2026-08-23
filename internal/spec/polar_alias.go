package spec

// polarAlias holds a live column of the airfoil polar so interpolated
// values can be written back into the same backing store the table uses.
type polarAlias struct {
	ys []float64
}

func aliasPolarColumn(ys []float64) polarAlias {
	return polarAlias{ys: ys}
}

func (p polarAlias) writeThrough(idx int, v float64) {
	if p.ys == nil {
		return
	}
	if idx < 0 || idx >= len(p.ys) {
		return
	}
	p.ys[idx] = v
}
