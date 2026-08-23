package bem

import "fmt"

// NotConvergedError reports that the induction iteration hit the
// iteration cap while the largest residual was still above the
// tolerance. The caller can surface this message directly; the partially
// solved result is still available from the Solve return value.
type NotConvergedError struct {
	Iterations int
	Residual   float64
	Tolerance  float64
}

func (e NotConvergedError) Error() string {
	return fmt.Sprintf(
		"bem: did not converge within %d iterations (residual %.3e, tolerance %.1e)",
		e.Iterations, e.Residual, e.Tolerance,
	)
}
