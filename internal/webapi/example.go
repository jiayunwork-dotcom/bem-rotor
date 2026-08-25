package webapi

import "net/http"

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
