package bem

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
)

func CSVHeader() []string {
	return []string{
		"r", "radius_ratio", "lambda_r", "a", "ap",
		"phi_deg", "alpha_deg", "cl", "cd", "tip_loss",
		"dt", "dq", "dcp",
	}
}

func (r RotorResult) WriteCSV(w io.Writer) error {
	cw := csv.NewWriter(w)
	if err := cw.Write(CSVHeader()); err != nil {
		return err
	}
	for _, s := range r.Stations {
		row := []string{
			strconv.FormatFloat(s.R, 'f', 4, 64),
			strconv.FormatFloat(s.RadiusRatio, 'f', 4, 64),
			strconv.FormatFloat(s.LambdaR, 'f', 4, 64),
			strconv.FormatFloat(s.A, 'f', 6, 64),
			strconv.FormatFloat(s.AP, 'f', 6, 64),
			strconv.FormatFloat(s.PhiDeg, 'f', 4, 64),
			strconv.FormatFloat(s.AlphaDeg, 'f', 4, 64),
			strconv.FormatFloat(s.Cl, 'f', 4, 64),
			strconv.FormatFloat(s.Cd, 'f', 6, 64),
			strconv.FormatFloat(s.TipLoss, 'f', 4, 64),
			strconv.FormatFloat(s.DT, 'f', 3, 64),
			strconv.FormatFloat(s.DQ, 'f', 3, 64),
			strconv.FormatFloat(s.DCP, 'f', 6, 64),
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func (r RotorResult) Summary() string {
	state := "converged"
	if !r.Converged {
		state = "NOT converged"
	}
	return fmt.Sprintf(
		"%s Cp=%.4f Ct=%.4f cp_ratio=%.3f iterations=%d residual=%.3e power_w=%.1f",
		state, r.Cp, r.Ct, r.Cp/r.BetzLimit, r.Iterations, r.Residual, r.PowerW,
	)
}
