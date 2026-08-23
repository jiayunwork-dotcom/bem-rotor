// Package bem implements the blade element momentum iteration that turns
// a rotor case into per-station induction factors, element loads and the
// global power and thrust coefficients.
package bem

import (
	"fmt"
	"strings"
)

// Options tunes the induction iteration and the load model.
type Options struct {
	// Tolerance is the convergence bound on the largest induction-factor
	// update across all stations in a single pass.
	Tolerance float64
	// MaxIter is the hard iteration cap. Reaching it without meeting the
	// tolerance is reported as an error, never as a silently wrong result.
	MaxIter int
	// Relaxation damps every induction update as
	// x = x + relaxation*(xNew - x). Values below 1 slow the iteration
	// down but stabilise the classic momentum formulas.
	Relaxation float64
	// TipLoss enables the Prandtl tip loss factor F.
	TipLoss bool
	// Glauert enables the empirical Glauert (Buhl) correction once the
	// axial induction factor would exceed the 0.4 threshold.
	Glauert bool
	// FreeStream is a diagnostic mode that skips the induction iteration
	// and evaluates every element against the free-stream velocity. It is
	// meant for comparison with the converged solution and must stay off
	// for real cases.
	FreeStream bool
}

// GlauertThreshold is the axial induction factor above which the classic
// momentum formula is replaced by the empirical Glauert correction so
// that heavily loaded elements cannot drive a toward 1.
const GlauertThreshold = 0.4

// DefaultOptions returns the standard solver settings.
func DefaultOptions() Options {
	return Options{
		Tolerance:  1e-6,
		MaxIter:    300,
		Relaxation: 0.6,
		TipLoss:    true,
		Glauert:    true,
		FreeStream: false,
	}
}

// Normalise fills in unset values with the defaults, mirroring what
// NewSolver does. It returns the options so callers can chain.
func (o Options) Normalise() Options {
	if o.Tolerance <= 0 {
		o.Tolerance = 1e-6
	}
	if o.MaxIter <= 0 {
		o.MaxIter = 300
	}
	if o.Relaxation <= 0 {
		o.Relaxation = 0.6
	}
	if o.Relaxation > 1 {
		o.Relaxation = 1
	}
	return o
}

// String renders the active solver settings, useful for reporting which
// configuration produced a result.
func (o Options) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "tolerance=%.1e max_iter=%d relaxation=%.2f", o.Tolerance, o.MaxIter, o.Relaxation)
	if o.TipLoss {
		b.WriteString(" tip_loss=on")
	} else {
		b.WriteString(" tip_loss=off")
	}
	if o.Glauert {
		b.WriteString(" glauert=on")
	} else {
		b.WriteString(" glauert=off")
	}
	if o.FreeStream {
		b.WriteString(" free_stream=on")
	}
	return b.String()
}
