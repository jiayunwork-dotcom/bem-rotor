package spec

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func TestValidateRejectsZeroLambda(t *testing.T) {
	cs := ThreeBladeSpec()
	cs.TipSpeedRatio = 0
	err := cs.Validate()
	if err == nil {
		t.Fatal("expected error for tip_speed_ratio = 0, got nil")
	}
	if !strings.Contains(err.Error(), "tip_speed_ratio") {
		t.Errorf("error %q does not mention tip_speed_ratio", err)
	}
}

func TestValidateRejectsFewStations(t *testing.T) {
	cs := ThreeBladeSpec()
	cs.Stations = cs.Stations[:2]
	err := cs.Validate()
	if err == nil {
		t.Fatal("expected error for 2 stations, got nil")
	}
	if !strings.Contains(err.Error(), "at least 3") {
		t.Errorf("error %q does not mention the station count", err)
	}
}

func TestValidateRejectsUnsortedRadii(t *testing.T) {
	cs := ThreeBladeSpec()
	cs.Stations[2], cs.Stations[3] = cs.Stations[3], cs.Stations[2]
	err := cs.Validate()
	if err == nil {
		t.Fatal("expected error for unsorted radii, got nil")
	}
	if !strings.Contains(err.Error(), "strictly increasing") {
		t.Errorf("error %q does not mention strictly increasing", err)
	}
}

func TestValidateRejectsZeroRadius(t *testing.T) {
	cs := ThreeBladeSpec()
	cs.Stations[0].R = 0
	err := cs.Validate()
	if err == nil {
		t.Fatal("expected error for zero station radius, got nil")
	}
	if !strings.Contains(err.Error(), "radius must be positive") {
		t.Errorf("error %q does not mention radius must be positive", err)
	}
}

func TestValidateRejectsEmptyPolar(t *testing.T) {
	cs := ThreeBladeSpec()
	cs.Airfoil = Airfoil{}
	err := cs.Validate()
	if err == nil {
		t.Fatal("expected error for empty polar, got nil")
	}
	if !errors.Is(err, ErrEmptyPolar) {
		t.Errorf("expected ErrEmptyPolar, got %v", err)
	}
}

func TestLoadJSONCase(t *testing.T) {
	data := []byte(`{
		"name": "test",
		"blades": 2,
		"radius_m": 8,
		"tip_speed_ratio": 6,
		"stations": [
			{"r": 1.6, "chord": 0.8, "twist_deg": 15},
			{"r": 3.2, "chord": 0.6, "twist_deg": 9},
			{"r": 4.8, "chord": 0.4, "twist_deg": 4}
		],
		"airfoil": {
			"name": "p",
			"alpha_deg": [0, 5, 10],
			"cl": [0.4, 0.9, 1.2],
			"cd": [0.01, 0.012, 0.02]
		}
	}`)
	cs, err := LoadBytes(data)
	if err != nil {
		t.Fatalf("LoadBytes failed: %v", err)
	}
	if cs.Blades != 2 {
		t.Errorf("blades = %d, want 2", cs.Blades)
	}
	if cs.TipSpeedRatio != 6 {
		t.Errorf("tip_speed_ratio = %v, want 6", cs.TipSpeedRatio)
	}
	if len(cs.Stations) != 3 {
		t.Errorf("len(stations) = %d, want 3", len(cs.Stations))
	}
	if err := cs.Validate(); err != nil {
		t.Errorf("loaded case should be valid, got %v", err)
	}
}

func TestDefaultsApplied(t *testing.T) {
	cs := ThreeBladeSpec()
	cs.InflowMPS = 0
	cs.AirDensity = 0
	cs.ApplyDefaults()
	if cs.InflowMPS != DefaultInflowMPS {
		t.Errorf("inflow_mps = %v, want %v", cs.InflowMPS, DefaultInflowMPS)
	}
	if cs.AirDensity != DefaultAirDensity {
		t.Errorf("air_density = %v, want %v", cs.AirDensity, DefaultAirDensity)
	}
}

func TestPolarClCdInterp(t *testing.T) {
	a := Airfoil{
		AlphaDeg: []float64{0, 5, 10},
		Cl:       []float64{0.4, 0.9, 1.2},
		Cd:       []float64{0.010, 0.012, 0.020},
	}
	cl, cd := a.LiftDrag(2.5)
	if cl != 0.65 {
		t.Errorf("Cl(2.5) = %v, want 0.65", cl)
	}
	if cd != 0.011 {
		t.Errorf("Cd(2.5) = %v, want 0.011", cd)
	}
	// Extrapolation below the first point keeps the first segment slope.
	clLo := a.Lift(-2.5)
	wantLo := 0.4 + (-2.5)*((0.9-0.4)/5.0)
	if math.Abs(clLo-wantLo) > 1e-9 {
		t.Errorf("Cl(-2.5) = %v, want %v", clLo, wantLo)
	}
	clHi := a.Lift(15)
	wantHi := 1.2 + 5.0*((1.2-0.9)/5.0)
	if math.Abs(clHi-wantHi) > 1e-9 {
		t.Errorf("Cl(15) = %v, want %v", clHi, wantHi)
	}
}
