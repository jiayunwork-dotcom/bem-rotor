package webapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"bem-rotor/internal/spec"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	web := fstest.MapFS{
		"web/index.html": {Data: []byte("<!DOCTYPE html>")},
	}
	example, err := json.MarshalIndent(spec.ThreeBladeSpec(), "", "  ")
	if err != nil {
		t.Fatalf("marshal example: %v", err)
	}
	return NewServer(web, example)
}

func postCase(t *testing.T, srv *Server, path string, body []byte) (*httptest.ResponseRecorder, bemResponse) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	var resp bemResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response for %s: %v", path, err)
	}
	return rec, resp
}

func TestAPIBEMSuccess(t *testing.T) {
	srv := newTestServer(t)
	body, err := json.Marshal(spec.ThreeBladeSpec())
	if err != nil {
		t.Fatalf("marshal case: %v", err)
	}
	rec, resp := postCase(t, srv, "/api/bem", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	if !resp.Converged {
		t.Errorf("converged = false, want true (error %q)", resp.Error)
	}
	if resp.Cp <= 0 || resp.Cp > resp.BetzLimit {
		t.Errorf("Cp = %v, want 0 < Cp <= Betz %v", resp.Cp, resp.BetzLimit)
	}
	if resp.Error != "" {
		t.Errorf("error = %q, want empty", resp.Error)
	}
}

func TestAPIStations(t *testing.T) {
	srv := newTestServer(t)
	body, err := json.Marshal(spec.ThreeBladeSpec())
	if err != nil {
		t.Fatalf("marshal case: %v", err)
	}
	rec, resp := postCase(t, srv, "/api/stations", body)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if len(resp.Stations) != 9 {
		t.Fatalf("stations = %d, want 9", len(resp.Stations))
	}
	for i, s := range resp.Stations {
		if s.AlphaDeg == 0 && s.DT == 0 && s.DQ == 0 {
			t.Errorf("station %d reports all-zero loads, want real values", i)
		}
		if s.DT < 0 || s.DQ < 0 {
			t.Errorf("station %d has negative load: dT=%v dQ=%v", i, s.DT, s.DQ)
		}
	}
}

func TestAPIRejectsInvalidInput(t *testing.T) {
	srv := newTestServer(t)
	cs := spec.ThreeBladeSpec()
	cs.TipSpeedRatio = 0
	body, err := json.Marshal(cs)
	if err != nil {
		t.Fatalf("marshal case: %v", err)
	}
	rec, resp := postCase(t, srv, "/api/bem", body)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	if resp.Error == "" {
		t.Error("error body is empty, want the backend validation message")
	}
}

func TestAPICheck(t *testing.T) {
	srv := newTestServer(t)
	body, err := json.Marshal(spec.ThreeBladeSpec())
	if err != nil {
		t.Fatalf("marshal case: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/check", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %s)", rec.Code, rec.Body.String())
	}
	var resp checkResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode check response: %v", err)
	}
	if !resp.AllPass {
		t.Errorf("cross rules should all pass, got %+v", resp)
	}
	if len(resp.Sweep) == 0 {
		t.Error("check sweep is empty, want sampled lambda points")
	}
}

func TestAPIExample(t *testing.T) {
	srv := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/example", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	cs, err := spec.LoadBytes(rec.Body.Bytes())
	if err != nil {
		t.Fatalf("example payload is not a valid case: %v", err)
	}
	if cs.Blades != 3 {
		t.Errorf("example blades = %d, want 3", cs.Blades)
	}
	if len(cs.Stations) < 3 {
		t.Errorf("example stations = %d, want >= 3", len(cs.Stations))
	}
}
