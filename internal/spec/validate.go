package spec

import "fmt"

// validateStations checks the radial element list and the airfoil polar.
func validateStations(s *RotorSpec) error {
	if len(s.Stations) < 3 {
		return fmt.Errorf("%w, got %d", ErrNoStations, len(s.Stations))
	}
	for i, st := range s.Stations {
		if st.R <= 0 {
			return fmt.Errorf("station %d radius must be positive, got %v", i+1, st.R)
		}
		if st.R > s.RadiusM {
			return fmt.Errorf(
				"station %d radius %v exceeds rotor radius %v", i+1, st.R, s.RadiusM,
			)
		}
		if i > 0 && st.R <= s.Stations[i-1].R {
			return fmt.Errorf(
				"station radii must be strictly increasing: station %d radius %v <= station %d radius %v",
				i+1, st.R, i, s.Stations[i-1].R,
			)
		}
		if st.Chord <= 0 {
			return fmt.Errorf("station %d chord must be positive, got %v", i+1, st.Chord)
		}
	}
	return s.Airfoil.Validate()
}

// Validate checks the polar table in isolation.
func (a *Airfoil) Validate() error {
	if len(a.AlphaDeg) == 0 || len(a.Cl) == 0 || len(a.Cd) == 0 {
		return fmt.Errorf("%w", ErrEmptyPolar)
	}
	if len(a.AlphaDeg) < 2 {
		return fmt.Errorf("%w, got %d point", ErrShortPolar, len(a.AlphaDeg))
	}
	if len(a.AlphaDeg) != len(a.Cl) || len(a.AlphaDeg) != len(a.Cd) {
		return fmt.Errorf(
			"%w: alpha=%d cl=%d cd=%d",
			ErrPolarMismatch, len(a.AlphaDeg), len(a.Cl), len(a.Cd),
		)
	}
	for i := 1; i < len(a.AlphaDeg); i++ {
		if a.AlphaDeg[i] <= a.AlphaDeg[i-1] {
			return fmt.Errorf(
				"%w: alpha_deg[%d]=%v <= alpha_deg[%d]=%v",
				ErrPolarUnsorted, i, a.AlphaDeg[i], i-1, a.AlphaDeg[i-1],
			)
		}
	}
	return nil
}
