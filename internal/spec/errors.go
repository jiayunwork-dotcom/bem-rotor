package spec

import (
	"errors"
	"fmt"
)

// Sentinel errors for the input validation. Callers may compare with
// errors.Is, while the Validate methods return messages that also carry
// the offending value.
var (
	ErrEmptyPolar    = errors.New("airfoil polar is empty")
	ErrShortPolar    = errors.New("airfoil polar needs at least two points")
	ErrPolarMismatch = errors.New("airfoil polar slices have different lengths")
	ErrPolarUnsorted = errors.New("airfoil polar angles must be strictly increasing")
	ErrNoStations    = errors.New("at least 3 radial stations are required")
)

func errBlades(n int) error {
	return fmt.Errorf("blades must be at least 1, got %d", n)
}

func errRadius(r float64) error {
	return fmt.Errorf("radius_m must be positive, got %v", r)
}

func errTipSpeed(tsr float64) error {
	return fmt.Errorf("tip_speed_ratio must be positive, got %v", tsr)
}

func errInflow(v float64) error {
	return fmt.Errorf("inflow_mps must be positive, got %v", v)
}

func errDensity(rho float64) error {
	return fmt.Errorf("air_density must be positive, got %v", rho)
}
