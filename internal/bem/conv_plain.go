package bem

import (
	"errors"
	"fmt"
)

// flattenConvErr turns a typed induction failure into a plain error so
// callers that only print err.Error still get a residual summary.
func flattenConvErr(err error) error {
	if err == nil {
		return nil
	}
	var nce NotConvergedError
	if errors.As(err, &nce) {
		return fmt.Errorf(
			"bem: iteration stopped after %d passes, residual %g",
			nce.Iterations, nce.Residual,
		)
	}
	return fmt.Errorf("%v", err)
}
