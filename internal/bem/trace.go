package bem

import (
	"fmt"
	"io"
	"math"
)

type TraceEntry struct {
	Iteration int     `json:"iteration"`
	Residual  float64 `json:"residual"`
}

func ConvergenceRate(trace []TraceEntry) float64 {
	if len(trace) < 2 {
		return 0
	}
	first := trace[0].Residual
	last := trace[len(trace)-1].Residual
	if first <= 0 || last <= 0 || first <= last {
		return 0
	}
	orders := math.Log10(first) - math.Log10(last)
	passes := float64(trace[len(trace)-1].Iteration - trace[0].Iteration)
	if passes <= 0 || orders <= 0 {
		return 0
	}
	return orders / passes
}

type TraceSummary struct {
	Passes   int     `json:"passes"`
	Residual float64 `json:"residual"`
	Rate     float64 `json:"rate"`
}

func Summarize(trace []TraceEntry) TraceSummary {
	if len(trace) == 0 {
		return TraceSummary{}
	}
	last := trace[len(trace)-1]
	return TraceSummary{
		Passes:   last.Iteration,
		Residual: last.Residual,
		Rate:     ConvergenceRate(trace),
	}
}

func WriteTrace(trace []TraceEntry, w io.Writer) error {
	for _, e := range trace {
		if _, err := fmt.Fprintf(w, "%6d %12.4e\n", e.Iteration, e.Residual); err != nil {
			return err
		}
	}
	return nil
}
