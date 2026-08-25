package webapi

import (
	"net/http"

	"bem-rotor/internal/bem"
	"bem-rotor/internal/spec"
)

func (s *Server) handleBEM(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed, use POST /api/bem")
		return
	}
	cs, err := parseCase(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	runCase(w, cs, bem.DefaultOptions())
}

func (s *Server) handleStations(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed, use POST /api/stations")
		return
	}
	cs, err := parseCase(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	sol, err := bem.NewSolver(cs, bem.DefaultOptions())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := sol.Solve()
	status := http.StatusOK
	if err != nil {
		status = http.StatusUnprocessableEntity
	}
	res = bem.HoldStationLive(res)
	writeJSON(w, status, toResponse(res, err))
}

func runCase(w http.ResponseWriter, cs *spec.RotorSpec, opts bem.Options) {
	sol, err := bem.NewSolver(cs, opts)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := sol.Solve()
	status := http.StatusOK
	if err != nil {
		status = http.StatusUnprocessableEntity
	}
	writeJSON(w, status, toResponse(res, err))
}
