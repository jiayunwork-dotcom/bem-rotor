package bem

import (
	"testing"

	"bem-rotor/internal/spec"
)

func TestCpRisesWithLambda(t *testing.T) {
	cs := spec.ThreeBladeSpec()
	start, steps := SweepRange(cs.TipSpeedRatio)
	prev := -1.0
	for i := 0; i < steps; i++ {
		lambda := start + float64(i)
		cp, conv, err := sweepCp(cs, DefaultOptions(), lambda)
		if err != nil {
			t.Fatalf("sweepCp(lambda=%v) failed: %v", lambda, err)
		}
		if !conv {
			t.Fatalf("sweep point lambda=%v did not converge", lambda)
		}
		if i > 0 && cp < prev-0.01 {
			t.Errorf("Cp dropped from %v at lambda %v to %v at lambda %v",
				prev, lambda-1, cp, lambda)
		}
		prev = cp
	}
	first, _, _ := sweepCp(cs, DefaultOptions(), start)
	lastCp, _, _ := sweepCp(cs, DefaultOptions(), start+float64(steps-1))
	if lastCp-first < 0.05 {
		t.Errorf("Cp barely rose over the sweep: first=%v last=%v", first, lastCp)
	}
}

func TestSingleBladeLowersCp(t *testing.T) {
	cs := spec.ThreeBladeSpec()
	three, err := solveOnce(cs, DefaultOptions())
	if err != nil {
		t.Fatalf("three-blade solve failed: %v", err)
	}
	one := cs.Clone()
	one.Blades = 1
	single, err := solveOnce(one, DefaultOptions())
	if err != nil {
		t.Fatalf("one-blade solve failed: %v", err)
	}
	if single.Cp >= 0.8*three.Cp {
		t.Errorf("one-blade Cp = %v, want below 0.8 * three-blade Cp = %v", single.Cp, 0.8*three.Cp)
	}
}

func TestCrossRulesAllPass(t *testing.T) {
	cs := spec.ThreeBladeSpec()
	rep, err := CrossCheck(cs, DefaultOptions())
	if err != nil {
		t.Fatalf("CrossCheck failed: %v", err)
	}
	if !rep.CpRising {
		t.Errorf("rule 1 failed: Cp did not rise (sweep = %+v)", rep.Sweep)
	}
	if !rep.TipLoadLower {
		t.Errorf("rule 2 failed: tip dT with tip loss %v not lower than without %v",
			rep.TipDTLoss, rep.TipDTNoLoss)
	}
	if !rep.SingleBladeLower {
		t.Errorf("rule 3 failed: one-blade Cp %v not below three-blade Cp %v",
			rep.CpOneBlade, rep.CpThreeBlade)
	}
	if !rep.AllPass {
		t.Errorf("CrossCheck reported AllPass=false")
	}
}
