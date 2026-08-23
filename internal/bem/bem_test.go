package bem

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"

	"bem-rotor/internal/spec"
)

func solverFor(t *testing.T, mutate func(*spec.RotorSpec), opts Options) *Solver {
	t.Helper()
	cs := spec.ThreeBladeSpec()
	if mutate != nil {
		mutate(cs)
	}
	sol, err := NewSolver(cs, opts)
	if err != nil {
		t.Fatalf("NewSolver failed: %v", err)
	}
	return sol
}

func TestCpBelowBetzLimit(t *testing.T) {
	sol := solverFor(t, nil, DefaultOptions())
	res, err := sol.Solve()
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}
	if !res.Converged {
		t.Fatalf("expected converged solve, got converged=%v residual=%v", res.Converged, res.Residual)
	}
	if res.Cp <= 0 {
		t.Errorf("Cp = %v, want positive", res.Cp)
	}
	if res.Cp > BetzLimit+1e-9 {
		t.Errorf("Cp = %v, want <= Betz limit %v", res.Cp, BetzLimit)
	}
}

func TestInductionFactorsInRange(t *testing.T) {
	sol := solverFor(t, nil, DefaultOptions())
	res, err := sol.Solve()
	if err != nil {
		t.Fatalf("Solve failed: %v", err)
	}
	if len(res.Stations) != 9 {
		t.Fatalf("stations = %d, want 9", len(res.Stations))
	}
	for i, s := range res.Stations {
		if s.A <= 0 || s.A >= 0.5 {
			t.Errorf("station %d axial induction a = %v, want in (0, 0.5)", i, s.A)
		}
		if s.AP < 0 || s.AP >= 0.5 {
			t.Errorf("station %d tangential induction ap = %v, want in [0, 0.5)", i, s.AP)
		}
	}
}

func TestTipLossReducesTipLoad(t *testing.T) {
	withLoss := solverFor(t, nil, DefaultOptions())
	noLoss := solverFor(t, nil, Options{
		Tolerance: 1e-6, MaxIter: 300, Relaxation: 0.6,
		TipLoss: false, Glauert: true, FreeStream: false,
	})
	rw, err := withLoss.Solve()
	if err != nil {
		t.Fatalf("Solve with tip loss failed: %v", err)
	}
	rn, err := noLoss.Solve()
	if err != nil {
		t.Fatalf("Solve without tip loss failed: %v", err)
	}
	lastWith := rw.Stations[len(rw.Stations)-1].DT
	lastNo := rn.Stations[len(rn.Stations)-1].DT
	if lastWith >= lastNo {
		t.Errorf("tip station dT with tip loss = %v, want < without tip loss %v", lastWith, lastNo)
	}
}

func TestGlauertBoundsInduction(t *testing.T) {
	// A pathologically loaded rotor must never push the axial induction
	// factor to or above 1: the Glauert correction keeps every station
	// below the singularity. The solve may or may not converge; either
	// way the partial result must stay finite and bounded.
	sol := solverFor(t, func(cs *spec.RotorSpec) {
		for i := range cs.Stations {
			cs.Stations[i].Chord *= 4
		}
	}, DefaultOptions())
	res, err := sol.Solve()
	if err == nil {
		t.Log("heavy-load case converged; still checking the factor bounds")
	}
	if len(res.Stations) == 0 {
		t.Fatal("expected a partial station result, got none")
	}
	for i, s := range res.Stations {
		if math.IsNaN(s.A) || math.IsNaN(s.AP) || math.IsNaN(s.AlphaDeg) {
			t.Errorf("station %d produced NaN: a=%v ap=%v alpha=%v", i, s.A, s.AP, s.AlphaDeg)
		}
		if s.A >= 1 {
			t.Errorf("station %d axial induction a = %v, want < 1", i, s.A)
		}
	}
}

func TestGlauertCorrectionBounded(t *testing.T) {
	for _, k := range []float64{0.001, 0.1, 0.5, 0.75, 1.0, 1.3} {
		a := GlauertCorrection(k)
		if math.IsNaN(a) {
			t.Errorf("GlauertCorrection(%v) = NaN", k)
			continue
		}
		if a < 1.0/3.0 || a >= 1 {
			t.Errorf("GlauertCorrection(%v) = %v, want in [1/3, 1)", k, a)
		}
	}
}

func TestInductionIsRequired(t *testing.T) {
	// The high difficulty contract: skipping the induction iteration and
	// using the free-stream velocity directly must push Cp past the Betz
	// limit, proving that the iteration is what keeps the result physical.
	normal := solverFor(t, nil, DefaultOptions())
	rn, err := normal.Solve()
	if err != nil {
		t.Fatalf("normal Solve failed: %v", err)
	}
	free := solverFor(t, nil, Options{
		Tolerance: 1e-6, MaxIter: 300, Relaxation: 0.6,
		TipLoss: true, Glauert: true, FreeStream: true,
	})
	rf, err := free.Solve()
	if err != nil {
		t.Fatalf("free-stream Solve failed: %v", err)
	}
	if rf.Cp <= BetzLimit {
		t.Errorf("free-stream Cp = %v, want above Betz limit %v", rf.Cp, BetzLimit)
	}
	if rf.Cp <= rn.Cp {
		t.Errorf("free-stream Cp = %v, want above converged Cp = %v", rf.Cp, rn.Cp)
	}
	for i := range rf.Stations {
		if rf.Stations[i].AlphaDeg == rn.Stations[i].AlphaDeg {
			t.Errorf("station %d free-stream angle of attack %v should differ from converged %v",
				i, rf.Stations[i].AlphaDeg, rn.Stations[i].AlphaDeg)
		}
	}
}

func TestNonConvergenceReported(t *testing.T) {
	sol := solverFor(t, nil, Options{
		Tolerance: 1e-12, MaxIter: 3, Relaxation: 0.6,
		TipLoss: true, Glauert: true, FreeStream: false,
	})
	res, err := sol.Solve()
	if err == nil {
		t.Fatal("expected a not-converged error, got nil")
	}
	var nce NotConvergedError
	if !errors.As(err, &nce) {
		t.Fatalf("expected NotConvergedError, got %T (%v)", err, err)
	}
	if res.Converged {
		t.Error("result marked converged despite the iteration cap")
	}
	if !strings.Contains(err.Error(), "did not converge") {
		t.Errorf("error %q does not mention did not converge", err)
	}
}

func TestDeterministicSolve(t *testing.T) {
	sol1 := solverFor(t, nil, DefaultOptions())
	res1, err := sol1.Solve()
	if err != nil {
		t.Fatalf("first Solve failed: %v", err)
	}
	sol2 := solverFor(t, nil, DefaultOptions())
	res2, err := sol2.Solve()
	if err != nil {
		t.Fatalf("second Solve failed: %v", err)
	}
	if !reflect.DeepEqual(res1, res2) {
		t.Error("two solves of the same case differ")
	}
}
