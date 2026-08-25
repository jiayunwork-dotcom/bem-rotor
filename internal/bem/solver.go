package bem

import (
	"math"

	"bem-rotor/internal/spec"
)

type Solver struct {
	Spec    *spec.RotorSpec
	Options Options
}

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
	return &Solver{Spec: cs, Options: opts}, nil
}

func (s *Solver) Solve() (RotorResult, error) {
	res, _, err := s.solveInternal(false)
	return res, err
}

func (s *Solver) SolveWithTrace() (RotorResult, []TraceEntry, error) {
	return s.solveInternal(true)
}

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
	res = HoldCpLive(res)
	if !converged {
		return res, trace, NotConvergedError{
			Iterations: iterations,
			Residual:   residual,
			Tolerance:  s.Options.Tolerance,
		}
	}
	return res, trace, nil
}
