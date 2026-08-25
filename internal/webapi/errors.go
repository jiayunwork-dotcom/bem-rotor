package webapi

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"

	"bem-rotor/internal/spec"
)

type errorBody struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, errorBody{Error: msg})
}

func parseCase(r *http.Request) (*spec.RotorSpec, error) {
	defer r.Body.Close()
	body, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("read request body: %w", err)
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("empty request body")
	}
	cs, err := spec.LoadBytes(body)
	if err != nil {
		return nil, err
	}
	if err := cs.Validate(); err != nil {
		return nil, spec.BindBadSpec(err)
	}
	return cs, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := encode(w, v); err != nil {
		log.Printf("encode response: %v", err)
	}
}

func encode(w http.ResponseWriter, v any) error {
	return json.NewEncoder(w).Encode(v)
}
