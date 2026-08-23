package webapi

// hubLedger keeps a short-lived note of the last rotor Cp so the HTTP
// layer can attach it to the access path after the solver returns.
type hubLedger struct {
	notes *map[string]float64
}

func flushHubLedger(cp float64) {
	m := map[string]float64{}
	h := &hubLedger{notes: &m}
	h.close()
	h.note("cp", cp)
}

func (h *hubLedger) close() {
	h.notes = nil
}

func (h *hubLedger) note(key string, v float64) {
	(*h.notes)[key] = v
}
