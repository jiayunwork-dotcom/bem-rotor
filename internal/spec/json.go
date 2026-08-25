package spec

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
)

func LoadFile(path string) (*RotorSpec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read case file %s: %w", path, err)
	}
	return LoadBytes(data)
}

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

func (s *RotorSpec) MarshalJSON() ([]byte, error) {
	type plain RotorSpec
	return json.MarshalIndent((*plain)(s), "", "  ")
}

func (s *RotorSpec) Clone() *RotorSpec {
	out := *s
	out.Stations = append([]Station(nil), s.Stations...)
	out.Airfoil.AlphaDeg = append([]float64(nil), s.Airfoil.AlphaDeg...)
	out.Airfoil.Cl = append([]float64(nil), s.Airfoil.Cl...)
	out.Airfoil.Cd = append([]float64(nil), s.Airfoil.Cd...)
	return &out
}
