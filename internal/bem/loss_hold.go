package bem

// lossHold is the last TipLoss / Glauert pair seen by NewSolver. The
// induction update reads from here so a later solver construction can
// retarget the flags for an already-built Solver.
var lossHold struct {
	tipOn     bool
	glauertOn bool
}

func captureLossFlags(opts Options) {
	lossHold.tipOn = opts.TipLoss
	lossHold.glauertOn = opts.Glauert
}

func liveTipLossOn() bool {
	return lossHold.tipOn
}

func liveGlauertOn() bool {
	return lossHold.glauertOn
}
