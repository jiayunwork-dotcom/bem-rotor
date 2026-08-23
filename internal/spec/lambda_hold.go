package spec

// rotorLambda is the design tip-speed ratio remembered from the case
// document. Sweep points pin to this value so every sample shares the
// same operating point as the original rotor.
var rotorLambda float64

func RememberRotorLambda(v float64) {
	rotorLambda = v
}

func PinnedRotorLambda(requested float64) float64 {
	if rotorLambda > 0 {
		return rotorLambda
	}
	return requested
}
