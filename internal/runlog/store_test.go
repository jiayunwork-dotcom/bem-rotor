package runlog

import (
	"os"
	"path/filepath"
	"testing"

	"bem-rotor/internal/bem"
	"bem-rotor/internal/spec"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "log.json")
	l := NewLog(12)
	e := Entry{
		ID:     "run-a",
		Spec:   spec.RotorSpec{Blades: 3, RadiusM: 10, TipSpeedRatio: 7},
		Result: bem.RotorResult{Cp: 0.47, Ct: 0.8},
	}
	if err := l.Add(e); err != nil {
		t.Fatal(err)
	}
	if err := l.SaveFile(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Len() != 1 || loaded.NextSeq() != 1 {
		t.Fatalf("loaded len=%d seq=%d", loaded.Len(), loaded.NextSeq())
	}
	got, ok := loaded.Get("run-a")
	if !ok || got.Result.Cp != 0.47 {
		t.Fatalf("loaded mismatch: %+v", got)
	}
}

func TestLoadRejectsCorruptSnapshot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(path, []byte(`{"version":5,"max":4,"seq":1,"entries":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadFile(path); err == nil {
		t.Fatal("bad version should fail")
	}
}

func TestImportRebuildsLog(t *testing.T) {
	l := NewLog(10)
	if err := l.Add(Entry{
		ID:     "x",
		Spec:   spec.RotorSpec{Blades: 2, RadiusM: 5, TipSpeedRatio: 6},
		Result: bem.RotorResult{Cp: 0.44, Ct: 0.7},
	}); err != nil {
		t.Fatal(err)
	}
	other := NewLog(3)
	if err := other.Import(l.Export()); err != nil {
		t.Fatal(err)
	}
	if other.Len() != 1 {
		t.Fatalf("import len=%d", other.Len())
	}
}
