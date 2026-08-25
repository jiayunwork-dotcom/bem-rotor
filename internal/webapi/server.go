package webapi

import (
	"io/fs"
	"log"
	"net/http"
)

type Server struct {
	mux     *http.ServeMux
	example []byte
}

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

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) ListenAndServe(addr string) error {
	log.Printf("bem-rotor web console on http://localhost%s", addr)
	return http.ListenAndServe(addr, s.HandlerWithLog())
}
