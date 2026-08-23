package webapi

import "net/http"

// handleExample serves GET /api/example returning the built-in
// three-blade case so the page can load a working input with one click.
func (s *Server) handleExample(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed, use GET /api/example")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write(s.example); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}
