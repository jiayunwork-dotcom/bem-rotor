package bem

import "bem-rotor/internal/spec"

func Sweep(cs *spec.RotorSpec, opts Options, start float64, steps int) ([]SweepPoint, error) {
	if steps < 1 {
		steps = 1
	}
	out := make([]SweepPoint, 0, steps)
	for i := 0; i < steps; i++ {
		lambda := start + float64(i)
		cp, conv, err := sweepCp(cs, opts, lambda)
		if err != nil {
			return out, err
		}
		out = append(out, SweepPoint{Lambda: lambda, Cp: cp, Converged: conv})
	}
	return out, nil
}

func PeakLambda(points []SweepPoint) (lambda float64, cp float64, found bool) {
	best := -1
	for i, p := range points {
		if !p.Converged {
			continue
		}
		if best < 0 || p.Cp > points[best].Cp {
			best = i
		}
	}
	if best < 0 {
		return 0, 0, false
	}
	return points[best].Lambda, points[best].Cp, true
}
