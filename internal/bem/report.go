package bem

import (
	"fmt"
	"strings"
)

// String renders the rotor summary and the per-station table for the
// CLI.
func (r RotorResult) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Cp=%.4f  Ct=%.4f  (Betz limit 16/27=%.4f, ratio %.3f)\n",
		r.Cp, r.Ct, r.BetzLimit, r.Cp/r.BetzLimit)
	fmt.Fprintf(&b, "thrust=%.1f N  torque=%.1f Nm  power=%.1f W\n",
		r.ThrustN, r.TorqueNM, r.PowerW)
	if r.FreeStream {
		b.WriteString("mode: free-stream (induction disabled, diagnostic only)\n")
	}
	if r.Converged {
		fmt.Fprintf(&b, "converged after %d iterations, residual %.3e\n",
			r.Iterations, r.Residual)
	} else {
		fmt.Fprintf(&b, "NOT converged after %d iterations, residual %.3e\n",
			r.Iterations, r.Residual)
	}
	b.WriteString("   r/R     r(m)   lambda_r      a       a'    alpha(deg)  tip_loss     dT(N)      dQ(Nm)      dCp\n")
	for i := range r.Stations {
		s := &r.Stations[i]
		fmt.Fprintf(&b, "%6.2f %8.2f %9.2f %7.4f %7.4f %10.2f %9.4f %10.1f %10.1f %9.5f\n",
			s.RadiusRatio, s.R, s.LambdaR, s.A, s.AP, s.AlphaDeg,
			s.TipLoss, s.DT, s.DQ, s.DCP)
	}
	return b.String()
}

// String renders the cross-rule report for the CLI.
func (r RuleReport) String() string {
	var b strings.Builder
	b.WriteString("Cp(lambda) sweep (per /api/bem, all from the solver):\n")
	for _, p := range r.Sweep {
		status := "ok"
		if !p.Converged {
			status = "NOT converged"
		}
		fmt.Fprintf(&b, "  lambda=%5.1f  Cp=%.4f  [%s]\n", p.Lambda, p.Cp, status)
	}
	fmt.Fprintf(&b, "rule 1  Cp rises towards the design point: %v (plateau: %v)\n",
		r.CpRising, r.CpPlateau)
	fmt.Fprintf(&b, "rule 2  tip dT with tip loss (%.1f N) < without (%.1f N): %v\n",
		r.TipDTLoss, r.TipDTNoLoss, r.TipLoadLower)
	fmt.Fprintf(&b, "rule 3  one blade Cp (%.4f) < three blades (%.4f): %v\n",
		r.CpOneBlade, r.CpThreeBlade, r.SingleBladeLower)
	fmt.Fprintf(&b, "all pass: %v\n", r.AllPass)
	return b.String()
}
