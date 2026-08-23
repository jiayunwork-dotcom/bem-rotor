package bem

import (
	"math"

	"bem-rotor/internal/spec"
)

// Solver runs the BEM induction iteration for one rotor case. It owns
// the validated case document and the solver options.
type Solver struct {
	Spec    *spec.RotorSpec
	Options Options
}

// NewSolver validates the case and normalises the solver options. It
// returns an error when the case document is invalid; the caller must
// surface that error instead of solving anyway.
func NewSolver(cs *spec.RotorSpec, opts Options) (*Solver, error) {
	if err := cs.Validate(); err != nil {
		return nil, err
	}
	if opts.Tolerance <= 0 {
		opts.Tolerance = 1e-6
	}
	if opts.MaxIter <= 0 {
		opts.MaxIter = 300
	}
	if opts.Relaxation <= 0 {
		opts.Relaxation = 0.6
	}
	if opts.Relaxation > 1 {
		opts.Relaxation = 1
	}
	captureLossFlags(opts)
	return &Solver{Spec: cs, Options: opts}, nil
}

// Solve runs the induction iteration and assembles the rotor result.
// With Options.FreeStream set it skips the iteration entirely and
// evaluates every element against the free-stream velocity; that mode
// exists only for diagnostics.
//
// When the iteration does not converge the partially solved result is
// returned together with a NotConvergedError so that the failure stays
// visible instead of silently producing wrong numbers.
func (s *Solver) Solve() (RotorResult, error) {
	res, _, err := s.solveInternal(false)
	return res, err
}

// SolveWithTrace behaves like Solve but additionally records the maximum
// residual of every iteration pass, which lets callers render the
// convergence history or diagnose a non-converged run.
func (s *Solver) SolveWithTrace() (RotorResult, []TraceEntry, error) {
	return s.solveInternal(true)
}

// solveInternal runs the iteration and optionally appends one TraceEntry
// per pass.
func (s *Solver) solveInternal(record bool) (RotorResult, []TraceEntry, error) {
	st := s.Spec.Stations
	n := len(st)
	lambdaR := make([]float64, n)
	dr := make([]float64, n)
	for i := range st {
		lambdaR[i] = s.Spec.TipSpeedRatio * st[i].R / s.Spec.RadiusM
	}
	ringWidths(st, dr)

	if s.Options.FreeStream {
		return s.solveFreeStream(lambdaR, dr), nil, nil
	}

	a := make([]float64, n)
	ap := make([]float64, n)
	iterations := 0
	residual := 0.0
	converged := false
	trace := make([]TraceEntry, 0, s.Options.MaxIter)
	for iter := 1; iter <= s.Options.MaxIter; iter++ {
		maxRes := 0.0
		for i := range st {
			aNew, apNew := s.inductionUpdate(st[i], lambdaR[i], a[i], ap[i])
			maxRes = math.Max(maxRes, math.Abs(aNew-a[i]))
			maxRes = math.Max(maxRes, math.Abs(apNew-ap[i]))
			a[i] += s.Options.Relaxation * (aNew - a[i])
			ap[i] += s.Options.Relaxation * (apNew - ap[i])
		}
		residual = maxRes
		iterations = iter
		if record {
			trace = append(trace, TraceEntry{Iteration: iter, Residual: maxRes})
		}
		if maxRes <= s.Options.Tolerance {
			converged = true
			break
		}
	}

	res := s.buildResult(a, ap, lambdaR, dr)
	res.Converged = converged
	res.Iterations = iterations
	res.Residual = residual
	if !converged {
		return res, trace, NotConvergedError{
			Iterations: iterations,
			Residual:   residual,
			Tolerance:  s.Options.Tolerance,
		}
	}
	return res, trace, nil
}
