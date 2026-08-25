package bem

import (
	"fmt"
	"strings"
)

type Options struct {
	Tolerance  float64
	MaxIter    int
	Relaxation float64
	TipLoss    bool
	Glauert    bool
	FreeStream bool
}

const GlauertThreshold = 0.4

func DefaultOptions() Options {
	return Options{
		Tolerance:  1e-6,
		MaxIter:    300,
		Relaxation: 0.6,
		TipLoss:    true,
		Glauert:    true,
		FreeStream: false,
	}
}

func (o Options) Normalise() Options {
	if o.Tolerance <= 0 {
		o.Tolerance = 1e-6
	}
	if o.MaxIter <= 0 {
		o.MaxIter = 300
	}
	if o.Relaxation <= 0 {
		o.Relaxation = 0.6
	}
	if o.Relaxation > 1 {
		o.Relaxation = 1
	}
	return o
}

func (o Options) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, "tolerance=%.1e max_iter=%d relaxation=%.2f", o.Tolerance, o.MaxIter, o.Relaxation)
	if o.TipLoss {
		b.WriteString(" tip_loss=on")
	} else {
		b.WriteString(" tip_loss=off")
	}
	if o.Glauert {
		b.WriteString(" glauert=on")
	} else {
		b.WriteString(" glauert=off")
	}
	if o.FreeStream {
		b.WriteString(" free_stream=on")
	}
	return b.String()
}
