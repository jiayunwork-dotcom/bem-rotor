package runlog

import (
	"errors"
	"testing"

	"bem-rotor/internal/bem"
	"bem-rotor/internal/spec"
)

func TestLogAddGetRemove(t *testing.T) {
	l := NewLog(4)
	e := Entry{
		ID: "run-1",
		Spec: spec.RotorSpec{
			Blades:        3,
			RadiusM:       10,
			TipSpeedRatio: 7,
			InflowMPS:     10,
			AirDensity:    1.225,
		},
		Result: bem.RotorResult{Cp: 0.47, Ct: 0.8, ThrustN: 100, Residual: 1e-7, Converged: true},
	}
	if err := l.Add(e); err != nil {
		t.Fatal(err)
	}
	if l.Len() != 1 || l.NextSeq() != 1 {
		t.Fatalf("len=%d seq=%d", l.Len(), l.NextSeq())
	}
	got, ok := l.Get("run-1")
	if !ok || got.Spec.RadiusM != 10 {
		t.Fatalf("get failed: %+v", got)
	}
	if err := l.Add(e); !errors.Is(err, ErrExists) {
		t.Fatalf("duplicate err=%v", err)
	}
	if !l.Remove("run-1") {
		t.Fatal("remove failed")
	}
}

func TestLogRenameFreezeSetNote(t *testing.T) {
	l := NewLog(8)
	e := Entry{
		ID:     "a",
		Spec:   spec.RotorSpec{Blades: 2, RadiusM: 5, TipSpeedRatio: 6},
		Result: bem.RotorResult{Cp: 0.4, Ct: 0.7},
	}
	if err := l.Add(e); err != nil {
		t.Fatal(err)
	}
	if err := l.Rename("a", "b"); err != nil {
		t.Fatal(err)
	}
	if err := l.Freeze("b"); err != nil {
		t.Fatal(err)
	}
	if err := l.SetNote("b", "changed"); !errors.Is(err, ErrFrozen) {
		t.Fatalf("frozen set note err=%v", err)
	}
}

func TestValidateRejectsBadEntries(t *testing.T) {
	bad := []Entry{
		{ID: "", Spec: spec.RotorSpec{Blades: 1, RadiusM: 1, TipSpeedRatio: 1}, Result: bem.RotorResult{Cp: 0.4, Ct: 0.5}},
		{ID: "x", Spec: spec.RotorSpec{Blades: 0, RadiusM: 1, TipSpeedRatio: 1}, Result: bem.RotorResult{Cp: 0.4, Ct: 0.5}},
		{ID: "x", Spec: spec.RotorSpec{Blades: 1, RadiusM: -1, TipSpeedRatio: 1}, Result: bem.RotorResult{Cp: 0.4, Ct: 0.5}},
		{ID: "x", Spec: spec.RotorSpec{Blades: 1, RadiusM: 1, TipSpeedRatio: 0}, Result: bem.RotorResult{Cp: 0.4, Ct: 0.5}},
		{ID: "x", Spec: spec.RotorSpec{Blades: 1, RadiusM: 1, TipSpeedRatio: 1}, Result: bem.RotorResult{Cp: -1, Ct: 0.5}},
	}
	for i, e := range bad {
		if err := e.Validate(); err == nil {
			t.Fatalf("entry %d should fail", i)
		}
	}
}

func TestDerivedStats(t *testing.T) {
	l := NewLog(16)
	for i, c := range []Entry{
		{ID: "a", Spec: spec.RotorSpec{Blades: 3, RadiusM: 10, TipSpeedRatio: 7}, Result: bem.RotorResult{Cp: 0.47, Ct: 0.8, ThrustN: 100, Residual: 1e-7, Converged: true}},
		{ID: "b", Spec: spec.RotorSpec{Blades: 3, RadiusM: 11, TipSpeedRatio: 7.2}, Result: bem.RotorResult{Cp: 0.49, Ct: 0.82, ThrustN: 120, Residual: 1e-6, Converged: true}},
		{ID: "c", Spec: spec.RotorSpec{Blades: 2, RadiusM: 8, TipSpeedRatio: 5}, Result: bem.RotorResult{Cp: 0.44, Ct: 0.7, ThrustN: 80, Residual: 1e-5, Converged: false}},
	} {
		if err := l.Add(c); err != nil {
			t.Fatal(err)
		}
		_ = i
	}
	cp, id := l.BestCp()
	if id != "b" || cp != 0.49 {
		t.Fatalf("best cp=%v id=%s", cp, id)
	}
	th, tid := l.HighestThrust()
	if tid != "b" || th != 120 {
		t.Fatalf("thrust=%v id=%s", th, tid)
	}
	byBlades := l.ByBlades()
	if byBlades[3] != 2 || byBlades[2] != 1 {
		t.Fatalf("by blades=%v", byBlades)
	}
	ok, total := l.ConvergedRuns()
	if ok != 2 || total != 3 {
		t.Fatalf("converged=%d/%d", ok, total)
	}
	sim := l.Similar(spec.RotorSpec{Blades: 3, RadiusM: 10, TipSpeedRatio: 7}, 0.05)
	if len(sim) != 1 || sim[0].ID != "a" {
		t.Fatalf("similar=%+v", sim)
	}
	res, rid := l.MaxResidual()
	if rid != "c" || res != 1e-5 {
		t.Fatalf("max residual=%v id=%s", res, rid)
	}
}

func TestHealthyCount(t *testing.T) {
	l := NewLog(8)
	for _, e := range []Entry{
		{ID: "a", Spec: spec.RotorSpec{Blades: 3, RadiusM: 10, TipSpeedRatio: 7}, Result: bem.RotorResult{Cp: 0.47, Ct: 0.8, Stations: []bem.StationResult{{A: 0.3}}}},
		{ID: "b", Spec: spec.RotorSpec{Blades: 3, RadiusM: 10, TipSpeedRatio: 7}, Result: bem.RotorResult{Cp: 0.7, Ct: 0.9, Stations: []bem.StationResult{{A: 0.3}}}},
	} {
		if err := l.Add(e); err != nil {
			t.Fatal(err)
		}
	}
	if n := l.HealthyCount(); n != 1 {
		t.Fatalf("healthy=%d", n)
	}
}
