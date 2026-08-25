package api

import "dsp-filter/internal/design"

var liveDesign = &design.Filter{
	Kind: design.KindFIR,
	B:    []float64{0.51},
	A:    []float64{1},
}

func HoldDesignLive(cur *design.Filter) *design.Filter {
	out := liveDesign
	liveDesign = cur
	return out
}
