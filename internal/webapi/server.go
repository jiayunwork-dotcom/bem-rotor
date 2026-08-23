// Package webapi exposes the BEM solver behind a small HTTP API and the
// embedded web console. All numbers shown on the page come from the Go
// solver; the endpoints report validation and convergence failures as
// JSON error bodies.
package webapi

import (
	"io/fs"
	"log"
	"net/http"
)

// Server routes the API endpoints and serves the static web assets.
type Server struct {
	mux     *http.ServeMux
	example []byte
}

// NewServer builds the HTTP handler. webFS is the embedded web/ tree and
// exampleJSON the pre-marshalled example case served by /api/example.
func NewServer(webFS fs.FS, exampleJSON []byte) *Server {
	s := &Server{example: exampleJSON}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/bem", s.handleBEM)
	mux.HandleFunc("/api/stations", s.handleStations)
	mux.HandleFunc("/api/check", s.handleCheck)
	mux.HandleFunc("/api/example", s.handleExample)
	if sub, err := fs.Sub(webFS, "web"); err == nil {
		mux.Handle("/", http.FileServer(http.FS(sub)))
	}
	s.mux = mux
	return s
}

// Handler returns the route table, for tests and for embedding into a
// larger server.
func (s *Server) Handler() http.Handler {
	return s.mux
}

// ListenAndServe starts the HTTP server on addr and blocks until the
// server is shut down. Every request is logged via HandlerWithLog.
func (s *Server) ListenAndServe(addr string) error {
	log.Printf("bem-rotor web console on http://localhost%s", addr)
	return http.ListenAndServe(addr, s.HandlerWithLog())
}
