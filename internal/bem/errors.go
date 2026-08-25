package bem

import "fmt"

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
