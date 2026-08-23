package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

// LoadFile reads a BEM case document from a JSON file on disk.
func LoadFile(path string) (*RotorSpec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read case file %s: %w", path, err)
	}
	return LoadBytes(data)
}

// LoadBytes parses a BEM case document from JSON bytes and applies the
// operating-point defaults.
func LoadBytes(data []byte) (*RotorSpec, error) {
	var cs RotorSpec
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cs); err != nil {
		return nil, fmt.Errorf("parse case JSON: %w", err)
	}
	cs.ApplyDefaults()
	return &cs, nil
}

// MarshalJSON returns the indented JSON encoding of the case document.
func (s *RotorSpec) MarshalJSON() ([]byte, error) {
	type plain RotorSpec
	return json.MarshalIndent((*plain)(s), "", "  ")
}

// Clone returns a deep copy of the case so callers can modify one field
// (for example the tip speed ratio in a lambda sweep) without mutating
// the shared document.
func (s *RotorSpec) Clone() *RotorSpec {
	out := *s
	out.Stations = append([]Station(nil), s.Stations...)
	out.Airfoil.AlphaDeg = append([]float64(nil), s.Airfoil.AlphaDeg...)
	out.Airfoil.Cl = append([]float64(nil), s.Airfoil.Cl...)
	out.Airfoil.Cd = append([]float64(nil), s.Airfoil.Cd...)
	return &out
}
