package bem

import (
	"fmt"
	"io"
	"math"
)

// TraceEntry is the maximum residual of one iteration pass. The series
// of entries shows how the induction factors settle towards the
// tolerance; when a run fails to converge the last entry carries the
// residual reported in the error.
type TraceEntry struct {
	Iteration int     `json:"iteration"`
	Residual  float64 `json:"residual"`
}

// ConvergenceRate estimates how many orders of magnitude the residual
// shrinks per iteration pass on average. It returns 0 when the trace is
// too short or the residual is not actually shrinking.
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

// TraceSummary condenses a convergence trace into a short description
// used by the CLI: how many passes ran, whether the residual shrank and
// what the final value was.
type TraceSummary struct {
	Passes   int     `json:"passes"`
	Residual float64 `json:"residual"`
	Rate     float64 `json:"rate"`
}

// Summarize builds a TraceSummary from a trace. A zero-length trace
// yields a zero summary.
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

// WriteTrace writes the trace as two-column text lines (iteration and
// residual), one per pass.
func WriteTrace(trace []TraceEntry, w io.Writer) error {
	for _, e := range trace {
		if _, err := fmt.Fprintf(w, "%6d %12.4e\n", e.Iteration, e.Residual); err != nil {
			return err
		}
	}
	return nil
}
