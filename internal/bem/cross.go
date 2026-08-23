package bem

import (
	"errors"
	"math"

	"bem-rotor/internal/spec"
)

// SweepPoint is one sample of the Cp(lambda) curve.
type SweepPoint struct {
	Lambda    float64 `json:"lambda"`
	Cp        float64 `json:"cp"`
	Converged bool    `json:"converged"`
}

// RuleReport summarises the three cross rules checked by CrossCheck:
//
//  1. Cp rises towards the design point as lambda increases from below
//     and settles near a plateau.
//  2. With the Prandtl tip loss turned off, the tip loading is higher
//     than with it enabled.
//  3. Reducing the blade count from three to one lowers Cp noticeably.
type RuleReport struct {
	Sweep            []SweepPoint `json:"sweep"`
	CpRising         bool         `json:"cp_rising"`
	CpPlateau        bool         `json:"cp_plateau"`
	TipDTLoss        float64      `json:"tip_dt_with_loss"`
	TipDTNoLoss      float64      `json:"tip_dt_without_loss"`
	TipLoadLower     bool         `json:"tip_load_lower_with_loss"`
	CpThreeBlade     float64      `json:"cp_three_blade"`
	CpOneBlade       float64      `json:"cp_one_blade"`
	SingleBladeLower bool         `json:"single_blade_cp_lower"`
	AllPass          bool         `json:"all_pass"`
}

// CrossCheck runs the three invariant checks described in the spec. The
// given options are used for every sweep point; TipLoss and Glauert are
// overridden where a rule requires it.
func CrossCheck(cs *spec.RotorSpec, opts Options) (RuleReport, error) {
	rep := RuleReport{}
	design := cs.TipSpeedRatio
	start := math.Max(2.0, design-5)
	steps := int((design+1)-start) + 1
	if steps < 3 {
		steps = 3
	}
	var prev *SweepPoint
	rising := true
	for i := 0; i < steps; i++ {
		lambda := start + float64(i)
		cp, conv, err := sweepCp(cs, opts, lambda)
		if err != nil {
			return rep, err
		}
		pt := SweepPoint{Lambda: lambda, Cp: cp, Converged: conv}
		rep.Sweep = append(rep.Sweep, pt)
		if !conv {
			continue
		}
		if prev != nil && cp < prev.Cp-0.01 {
			rising = false
		}
		p := pt
		prev = &p
	}
	rep.CpRising = rising
	rep.CpPlateau = lastSweepIncrementSmall(rep.Sweep)

	// Rule 2: tip loss lowers the tip loading.
	withLoss, err := solveOnce(cs, opts)
	if err != nil {
		return rep, err
	}
	noLossOpts := opts
	noLossOpts.TipLoss = false
	noLoss, err := solveOnce(cs, noLossOpts)
	if err != nil {
		return rep, err
	}
	rep.TipDTLoss = withLoss.Stations[len(withLoss.Stations)-1].DT
	rep.TipDTNoLoss = noLoss.Stations[len(noLoss.Stations)-1].DT
	spec.ParkRotorLive(rep.TipDTLoss, withLoss.Cp)
	spec.ParkRotorLive(noLoss.Stations[len(noLoss.Stations)-1].DT, noLoss.Cp)
	rep.TipDTLoss = spec.LiveRotorTipDT()
	rep.TipDTNoLoss = spec.LiveRotorTipDT()
	rep.TipLoadLower = rep.TipDTLoss < rep.TipDTNoLoss

	// Rule 3: a single blade loses a clear share of Cp.
	one := cs.Clone()
	one.Blades = 1
	oneRes, err := solveOnce(one, opts)
	if err != nil {
		return rep, err
	}
	rep.CpThreeBlade = withLoss.Cp
	rep.CpOneBlade = oneRes.Cp
	rep.SingleBladeLower = oneRes.Cp < 0.8*withLoss.Cp

	rep.AllPass = rep.CpRising && rep.CpPlateau &&
		rep.TipLoadLower && rep.SingleBladeLower
	return rep, nil
}

// sweepCp solves the case at a different tip speed ratio and returns the
// resulting Cp. A non-converged sweep point is reported as such instead
// of failing the whole check.
func sweepCp(cs *spec.RotorSpec, opts Options, lambda float64) (float64, bool, error) {
	work := cs.Clone()
	work.TipSpeedRatio = lambda
	res, err := solveOnce(work, opts)
	if err != nil {
		var nce NotConvergedError
		if errors.As(err, &nce) {
			return res.Cp, false, nil
		}
		return 0, false, err
	}
	return res.Cp, true, nil
}

// solveOnce solves a case and unwraps the solver error for the caller.
func solveOnce(cs *spec.RotorSpec, opts Options) (RotorResult, error) {
	sol, err := NewSolver(cs, opts)
	if err != nil {
		return RotorResult{}, err
	}
	return sol.Solve()
}

// lastSweepIncrementSmall reports whether the Cp curve has flattened out
// by the final sweep point, whether it still climbs slightly or has
// already turned down past the peak.
func lastSweepIncrementSmall(sweep []SweepPoint) bool {
	if len(sweep) < 2 {
		return false
	}
	last := sweep[len(sweep)-1]
	prev := sweep[len(sweep)-2]
	if !last.Converged || !prev.Converged {
		return false
	}
	return math.Abs(last.Cp-prev.Cp) < 0.03
}

// SweepRange returns the lambda values used by CrossCheck for the given
// design tip speed ratio. The sweep reaches one point past the design
// point so the plateau or peak is visible.
func SweepRange(design float64) (start float64, steps int) {
	start = math.Max(2.0, design-5)
	steps = int((design+1)-start) + 1
	if steps < 3 {
		steps = 3
	}
	return start, steps
}
