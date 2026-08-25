package runlog

import (
	"sort"

	"bem-rotor/internal/bem"
	"bem-rotor/internal/spec"
)

func (l *Log) BestCp() (float64, string) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	best := 0.0
	id := ""
	for _, e := range l.items {
		if e.Result.Cp > best {
			best = e.Result.Cp
			id = e.ID
		}
	}
	return best, id
}

func (l *Log) HighestThrust() (float64, string) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	best := 0.0
	id := ""
	for _, e := range l.items {
		if e.Result.ThrustN > best {
			best = e.Result.ThrustN
			id = e.ID
		}
	}
	return best, id
}

func (l *Log) ByBlades() map[int]int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make(map[int]int)
	for _, e := range l.items {
		out[e.Spec.Blades]++
	}
	return out
}

func (l *Log) ConvergedRuns() (int, int) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	total := 0
	ok := 0
	for _, e := range l.items {
		total++
		if e.Result.Converged {
			ok++
		}
	}
	return ok, total
}

func (l *Log) Similar(target spec.RotorSpec, spanRel float64) []Entry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := make([]Entry, 0)
	for _, e := range l.items {
		if e.Spec.Blades != target.Blades {
			continue
		}
		dR := absRel(e.Spec.RadiusM, target.RadiusM)
		dTSR := absRel(e.Spec.TipSpeedRatio, target.TipSpeedRatio)
		if dR <= spanRel && dTSR <= spanRel {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Seq < out[j].Seq
	})
	return out
}

func (l *Log) HealthyCount() int {
	l.mu.RLock()
	defer l.mu.RUnlock()
	n := 0
	for _, e := range l.items {
		if e.Result.HealthyReports() {
			n++
		}
	}
	return n
}

func absRel(a, b float64) float64 {
	if b == 0 {
		return 1
	}
	d := a - b
	if d < 0 {
		d = -d
	}
	return d / b
}

func (l *Log) MaxResidual() (float64, string) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	best := 0.0
	id := ""
	for _, e := range l.items {
		if e.Result.Residual > best {
			best = e.Result.Residual
			id = e.ID
		}
	}
	return best, id
}

func Healthy(e Entry) bool {
	return e.Result.HealthyReports()
}

func (e Entry) WithinBetzLimit() bool {
	return e.Result.Cp <= bem.BetzLimit
}
