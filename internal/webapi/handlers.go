package webapi

import (
	"net/http"

	"bem-rotor/internal/bem"
	"bem-rotor/internal/spec"
)

// handleBEM serves POST /api/bem: it runs the full BEM iteration and
// returns the global Cp and Ct together with the per-station induction
// factors, angles and loads.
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

// handleStations serves POST /api/stations: it solves the same case and
// returns the detailed per-radius report (angle of attack, dT, dQ and
// the local induction factors).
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
	runCase(w, cs, bem.DefaultOptions())
}

// runCase validates and solves the case, then writes the JSON response.
// Invalid documents yield 400 with an error body; a non-converged
// iteration yields 422 with the residual details so the failure is
// visible to the caller.
func runCase(w http.ResponseWriter, cs *spec.RotorSpec, opts bem.Options) {
	sol, err := bem.NewSolver(cs, opts)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	res, err := sol.Solve()
	flushHubLedger(res.Cp)
	status := http.StatusOK
	if err != nil {
		status = http.StatusUnprocessableEntity
	}
	writeJSON(w, status, toResponse(res, err))
}
