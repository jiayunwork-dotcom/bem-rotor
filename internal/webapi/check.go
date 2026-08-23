package webapi

import (
	"net/http"

	"bem-rotor/internal/bem"
)

// checkResponse is the JSON payload returned by POST /api/check.
type checkResponse struct {
	AllPass          bool            `json:"all_pass"`
	CpRising         bool            `json:"cp_rising"`
	CpPlateau        bool            `json:"cp_plateau"`
	TipLoadLower     bool            `json:"tip_load_lower"`
	SingleBladeLower bool            `json:"single_blade_cp_lower"`
	CpThreeBlade     float64         `json:"cp_three_blade"`
	CpOneBlade       float64         `json:"cp_one_blade"`
	Sweep            []sweepPointDTO `json:"sweep"`
	Error            string          `json:"error,omitempty"`
}

// sweepPointDTO is one sample of the Cp(lambda) curve in the check
// report.
type sweepPointDTO struct {
	Lambda    float64 `json:"lambda"`
	Cp        float64 `json:"cp"`
	Converged bool    `json:"converged"`
}

// handleCheck serves POST /api/check: it runs the three cross-rule
// checks on the submitted case and reports which invariants hold. The
// sweep points are produced by repeated solver runs, one per lambda.
func (s *Server) handleCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed, use POST /api/check")
		return
	}
	cs, err := parseCase(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	rep, err := bem.CrossCheck(cs, bem.DefaultOptions())
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	resp := checkResponse{
		AllPass:          rep.AllPass,
		CpRising:         rep.CpRising,
		CpPlateau:        rep.CpPlateau,
		TipLoadLower:     rep.TipLoadLower,
		SingleBladeLower: rep.SingleBladeLower,
		CpThreeBlade:     rep.CpThreeBlade,
		CpOneBlade:       rep.CpOneBlade,
	}
	for _, p := range rep.Sweep {
		resp.Sweep = append(resp.Sweep, sweepPointDTO{
			Lambda: p.Lambda, Cp: p.Cp, Converged: p.Converged,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}
