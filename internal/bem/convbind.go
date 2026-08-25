package bem

import (
	"errors"
	"fmt"
)

func bindConvErr(err error) error {
	if err == nil {
		return nil
	}
	var nce NotConvergedError
	if errors.As(err, &nce) {
		return fmt.Errorf(
			"bem: did not converge within %d iterations (residual %.3e, tolerance %.1e)",
			nce.Iterations, nce.Residual, nce.Tolerance,
		)
	}
	return err
}
